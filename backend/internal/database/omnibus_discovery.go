package database

import (
	"context"
	"database/sql"
)

// DiscoverOmnibusBooks identifies likely collected comics in
// bounded batches without opening or decoding their archives.
func DiscoverOmnibusBooks(
	ctx context.Context,
	db *sql.DB,
	cursor string,
	limit int,
) ([]string, error) {
	if limit < 1 || limit > 64 {
		return nil, ErrAnalysisLimit
	}

	rows, err := db.QueryContext(ctx, `
SELECT b.id
FROM books b
JOIN libraries l ON l.id = b.library_id
WHERE b.available = 1
  AND l.type = 'comics'
  AND lower(b.format) IN ('cbz', 'cbr')
  AND b.id > ?
  AND (
      instr(lower(b.title), 'omnibus') > 0
      OR EXISTS (
          SELECT 1
          FROM book_metadata m
          WHERE m.book_id = b.id
            AND m.source_modified = b.modified
            AND m.source_size = b.size
            AND instr(lower(m.series), 'omnibus') > 0
      )
  )
ORDER BY b.id
LIMIT ?
`, cursor, limit)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	ids := make([]string, 0, limit)

	for rows.Next() {
		var id string

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, rows.Err()
}

// CountQueuedOmnibusJobs excludes completed and failed records.
func CountQueuedOmnibusJobs(
	ctx context.Context,
	db *sql.DB,
) (int, error) {
	var count int

	err := db.QueryRowContext(ctx, `
SELECT count(*)
FROM omnibus_analysis_jobs
WHERE status IN ('pending', 'running')
`).Scan(&count)

	return count, err
}
