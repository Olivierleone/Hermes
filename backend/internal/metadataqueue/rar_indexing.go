package metadataqueue

import (
	"context"
	"log"
	"os"
	"time"

	"hermes/internal/activity"
	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/librarysecurity"
)

const (
	rarIndexDiscoveryLimit = 128
	rarIndexRetryDelay     = time.Hour
)

type rarIndexAttempt struct {
	size       int64
	modified   int64
	retryAfter time.Time
}

// indexMissingRARArchives performs bounded incremental
// discovery using the existing metadata worker.
//
// Existing indexes are checked without opening archives.
// At most one missing archive is opened per scheduling pass.
func (w *Worker) indexMissingRARArchives(ctx context.Context) {
	if os.Getenv("HERMES_RAR_INDEX_DIR") == "" ||
		ctx.Err() != nil ||
		activity.Reader.Busy() {
		return
	}

	if !activity.Background.TryBeginMetadata() {
		return
	}

	defer activity.Background.EndMetadata()

	if ctx.Err() != nil || activity.Reader.Busy() {
		return
	}

	rows, err := w.db.QueryContext(ctx, `
SELECT id
FROM books
WHERE available = 1
  AND lower(format) = 'cbr'
  AND id > ?
ORDER BY id
LIMIT ?
`, w.rarIndexCursor, rarIndexDiscoveryLimit)

	if err != nil {
		log.Printf("RAR index discovery: %v", err)
		return
	}

	// Release database rows before authorization and archive I/O.
	ids := make([]string, 0, rarIndexDiscoveryLimit)

	for rows.Next() {
		var id string

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			log.Printf("RAR index discovery row: %v", err)
			return
		}

		ids = append(ids, id)
	}

	rowErr := rows.Err()
	rows.Close()

	if rowErr != nil {
		log.Printf("RAR index discovery: %v", rowErr)
		return
	}

	if len(ids) == 0 {
		w.rarIndexCursor = ""
		return
	}

	if w.rarIndexAttempts == nil {
		w.rarIndexAttempts = make(map[string]rarIndexAttempt)
	}

	now := time.Now()

	// Remove expired retry records.
	for id, attempt := range w.rarIndexAttempts {
		if !now.Before(attempt.retryAfter) {
			delete(w.rarIndexAttempts, id)
		}
	}

	for _, id := range ids {
		if ctx.Err() != nil || activity.Reader.Busy() {
			return
		}

		book, err := database.GetBook(w.db, id)

		if err != nil {
			w.rarIndexCursor = id
			continue
		}

		authorized, err := librarysecurity.AuthorizeArchive(
			w.db, book,
		)

		if err != nil {
			w.rarIndexCursor = id
			continue
		}

		if err := librarysecurity.ValidateArchiveSource(
			authorized.Path,
			book.Modified,
			book.Size,
		); err != nil {
			w.rarIndexCursor = id
			continue
		}

		// Fast path: no RAR header scan.
		if archive.RARIndexPresent(authorized.Path) {
			delete(w.rarIndexAttempts, id)
			w.rarIndexCursor = id
			continue
		}

		if archive.RARRetryDeferred(authorized.Path, now) {
			w.rarIndexCursor = id
			continue
		}

		if ctx.Err() != nil || activity.Reader.Busy() {
			return
		}

		started := time.Now()

		err = archive.PrepareRARIndex(authorized.Path)

		w.rarIndexCursor = id

		if err == nil &&
			archive.RARIndexPresent(authorized.Path) {

			delete(w.rarIndexAttempts, id)

			log.Printf(
				"RAR persistent index prepared: %s (%s)",
				id,
				time.Since(started),
			)
		} else {
			w.rarIndexAttempts[id] = rarIndexAttempt{
				size:       book.Size,
				modified:   book.Modified,
				retryAfter: time.Now().Add(rarIndexRetryDelay),
			}

			if err != nil {
				log.Printf(
					"RAR index preparation deferred: %s: %v",
					id,
					err,
				)
			} else {
				log.Printf(
					"RAR index unavailable; original reader retained: %s",
					id,
				)
			}
		}

		// Bound expensive work to one archive per pass.
		return
	}
}
