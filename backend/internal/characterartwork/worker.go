package characterartwork

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"sync"
	"time"
)

const (
	DefaultStorageBudget int64 = 2 << 30
	DefaultBatchSize           = 10
	MaxArtworkAttempts         = 4
)

var retryDelays = []time.Duration{
	time.Minute,
	5 * time.Minute,
	30 * time.Minute,
}

type WorkerConfig struct {
	StorageBudget int64
	BatchSize     int
	ReaderBusy    func() bool
}

type Worker struct {
	service *Service
	config  WorkerConfig
	mu      sync.Mutex
}

type BatchResult struct {
	Processed     int
	Downloaded    int
	CacheHits     int
	Failed        int
	ReaderPaused  bool
	BudgetReached bool
	StorageBytes  int64
}

func NewWorker(
	ctx context.Context,
	service *Service,
	config WorkerConfig,
) (*Worker, error) {
	if service == nil {
		return nil, fmt.Errorf("missing artwork service")
	}

	if config.StorageBudget == 0 {
		config.StorageBudget = DefaultStorageBudget
	}

	if config.BatchSize == 0 {
		config.BatchSize = DefaultBatchSize
	}

	if config.StorageBudget < MaxImageBytes ||
		config.BatchSize < 1 ||
		config.BatchSize > 100 {
		return nil, fmt.Errorf("invalid artwork worker configuration")
	}

	_, err := service.db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS character_artwork_retries (
            reference_id INTEGER PRIMARY KEY,
            attempts INTEGER NOT NULL DEFAULT 0,
            next_attempt_at INTEGER NOT NULL DEFAULT 0,
            last_error TEXT NOT NULL DEFAULT '',

            CHECK(attempts >= 0),

            FOREIGN KEY(reference_id)
                REFERENCES character_references(id)
                ON DELETE CASCADE
        );

        CREATE INDEX IF NOT EXISTS idx_character_artwork_retry_due
        ON character_artwork_retries(next_attempt_at);
    `)

	if err != nil {
		return nil, err
	}

	return &Worker{
		service: service,
		config:  config,
	}, nil
}

// DiskUsage counts all regular files in the dedicated cache,
// including orphaned artwork and temporary files.
func (w *Worker) DiskUsage() (int64, error) {
	entries, err := os.ReadDir(
		w.service.cache.directory,
	)

	if err != nil {
		return 0, err
	}

	var total int64

	for _, entry := range entries {
		info, err := entry.Info()

		if err != nil {
			return 0, err
		}

		if info.Mode().IsRegular() {
			total += info.Size()
		}
	}

	return total, nil
}

func (w *Worker) due(
	ctx context.Context,
	now int64,
) ([]int64, error) {
	rows, err := w.service.db.QueryContext(ctx, `
        SELECT r.id
        FROM character_references r
        LEFT JOIN character_artwork_retries j
            ON j.reference_id=r.id
        WHERE r.source='metron'
          AND r.status IN ('pending','failed')
          AND r.verification!='rejected'
          AND r.source_url!=''
          AND COALESCE(j.attempts,0) < ?
          AND COALESCE(j.next_attempt_at,0) <= ?
        ORDER BY
            COALESCE(j.next_attempt_at,0),
            r.id
        LIMIT ?
    `, MaxArtworkAttempts, now, w.config.BatchSize)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]int64, 0)

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		result = append(result, id)
	}

	return result, rows.Err()
}

func (w *Worker) recordFailure(
	ctx context.Context,
	id int64,
	now time.Time,
) error {
	tx, err := w.service.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	attempts := 0

	err = tx.QueryRowContext(ctx, `
        SELECT attempts
        FROM character_artwork_retries
        WHERE reference_id=?
    `, id).Scan(&attempts)

	if err != nil && err != sql.ErrNoRows {
		return err
	}

	attempts++

	next := int64(0)

	if attempts < MaxArtworkAttempts {
		next = now.Add(
			retryDelays[attempts-1],
		).Unix()
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO character_artwork_retries (
            reference_id,
            attempts,
            next_attempt_at,
            last_error
        )
        VALUES (?,?,?,'artwork retrieval failed')
        ON CONFLICT(reference_id)
        DO UPDATE SET
            attempts=excluded.attempts,
            next_attempt_at=excluded.next_attempt_at,
            last_error=excluded.last_error
    `, id, attempts, next)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// RunBatch processes a bounded batch of pending artwork.
// One worker instance serializes all its batches.
func (w *Worker) RunBatch(
	ctx context.Context,
) (BatchResult, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	var result BatchResult

	if err := ctx.Err(); err != nil {
		return result, err
	}

	usage, err := w.DiskUsage()

	if err != nil {
		return result, err
	}

	result.StorageBytes = usage

	if w.config.ReaderBusy != nil &&
		w.config.ReaderBusy() {
		result.ReaderPaused = true
		return result, nil
	}

	ids, err := w.due(ctx, time.Now().Unix())

	if err != nil {
		return result, err
	}

	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if w.config.ReaderBusy != nil &&
			w.config.ReaderBusy() {
			result.ReaderPaused = true
			break
		}

		// Reserve the maximum possible normalized image size.
		// Never evict existing portraits automatically.
		if result.StorageBytes >
			w.config.StorageBudget-MaxImageBytes {

			result.BudgetReached = true
			break
		}

		_, hit, fetchErr := w.service.Ensure(ctx, id)

		if err := ctx.Err(); err != nil {
			return result, err
		}

		result.Processed++

		if fetchErr != nil {
			result.Failed++

			if err := w.recordFailure(
				ctx, id, time.Now(),
			); err != nil {
				return result, err
			}
		} else {
			if hit {
				result.CacheHits++
			} else {
				result.Downloaded++
			}

			_, err := w.service.db.ExecContext(ctx, `
                DELETE FROM character_artwork_retries
                WHERE reference_id=?
            `, id)

			if err != nil {
				return result, err
			}
		}

		usage, err := w.DiskUsage()

		if err != nil {
			return result, err
		}

		result.StorageBytes = usage
	}

	return result, nil
}

// ReconcileMissing checks a bounded range of ready references.
// Missing files return to the download queue.
func (w *Worker) ReconcileMissing(
	ctx context.Context,
	afterID int64,
	limit int,
) (int64, int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if limit < 1 || limit > 100 {
		return afterID, 0,
			fmt.Errorf("invalid reconciliation limit")
	}

	rows, err := w.service.db.QueryContext(ctx, `
        SELECT id,COALESCE(cache_key,'')
        FROM character_references
        WHERE status='ready'
          AND source='metron'
          AND verification!='rejected'
          AND id>?
        ORDER BY id
        LIMIT ?
    `, afterID, limit)

	if err != nil {
		return afterID, 0, err
	}

	type entry struct {
		id  int64
		key string
	}

	entries := make([]entry, 0)

	for rows.Next() {
		var item entry

		if err := rows.Scan(
			&item.id, &item.key,
		); err != nil {
			rows.Close()
			return afterID, 0, err
		}

		entries = append(entries, item)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return afterID, 0, err
	}

	rows.Close()

	repaired := 0

	for _, item := range entries {
		ref, err := w.service.load(ctx, item.id)

		if err != nil {
			return afterID, repaired, err
		}

		afterID = item.id

		if _, ok := w.service.cached(ref); ok {
			continue
		}

		// Leave corrupt-file removal to the serialized
		// artwork service repair path.

		// Ensure already knows how to repair ready files.
		// Respect reader activity and the storage budget.
		if w.config.ReaderBusy != nil &&
			w.config.ReaderBusy() {
			return item.id - 1, repaired, nil
		}

		usage, err := w.DiskUsage()

		if err != nil {
			return item.id - 1, repaired, err
		}

		if usage > w.config.StorageBudget-MaxImageBytes {
			return item.id - 1, repaired, nil
		}

		if _, _, err := w.service.Ensure(ctx, item.id); err != nil {
			if err := ctx.Err(); err != nil {
				return item.id - 1, repaired, err
			}

			if err := w.recordFailure(
				ctx, item.id, time.Now(),
			); err != nil {
				return item.id - 1, repaired, err
			}

			continue
		}

		_, err = w.service.db.ExecContext(ctx, `
            DELETE FROM character_artwork_retries
            WHERE reference_id=?
        `, item.id)

		if err != nil {
			return item.id - 1, repaired, err
		}

		repaired++
	}

	return afterID, repaired, nil
}
