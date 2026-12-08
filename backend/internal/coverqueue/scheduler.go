package coverqueue

import (
	"database/sql"
	"fmt"

	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// BackgroundPriority identifies ordinary cover generation jobs.
const BackgroundPriority = 0

// VisiblePriority identifies covers requested during browsing.
const VisiblePriority = 100

// ScheduleResult summarizes the cover scheduling operation.
type ScheduleResult struct {
	Total   int `json:"total"`
	Cached  int `json:"cached"`
	Queued  int `json:"queued"`
	Missing int `json:"missing"`
}

// ScheduleLibrary discovers missing cached covers for a
// registered library and schedules persistent generation jobs.
//
// Existing cached covers are preserved. Database result sets
// are closed before individual jobs are scheduled.
func ScheduleLibrary(
	db *sql.DB,
	libraryID string,
) (ScheduleResult, error) {
	var result ScheduleResult

	const batchSize = 500

	for offset := 0; ; offset += batchSize {
		page, err := database.ListBooks(
			db,
			"",
			"",
			batchSize,
			offset,
			"",
			libraryID,
		)

		if err != nil {
			return result, err
		}

		for _, book := range page.Books {
			if !archive.IsSupported(book.Format) {
				continue
			}

			result.Total++

			destination := thumbnail.CoverPath(
				book.ID,
				book.Modified,
				book.Size,
			)

			release := thumbnail.CoverLocks.Acquire(destination)

			if thumbnail.CoverExists(destination) {
				release()
				result.Cached++
				continue
			}

			result.Missing++

			queued, err := database.ReconcileMissingCover(
				db,
				book.ID,
				book.Modified,
				book.Size,
				BackgroundPriority,
			)

			release()

			if err != nil {
				return result, fmt.Errorf(
					"schedule cover %s: %w",
					book.ID, err,
				)
			}

			if queued {
				result.Queued++
			}
		}

		if offset+len(page.Books) >= page.Total {
			break
		}
	}

	return result, nil
}
