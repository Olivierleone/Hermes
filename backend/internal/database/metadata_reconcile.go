package database

import "database/sql"

// ReconcileMetadataJobs reopens completed extraction jobs
// whose metadata or series context is missing or outdated.
//
// Failed and running jobs remain unchanged.
func ReconcileMetadataJobs(
	db *sql.DB,
	version int,
) (int64, error) {
	result, err := db.Exec(`
UPDATE metadata_jobs
SET status = 'pending',
    last_error = '',
    started_at = NULL,
    completed_at = NULL,
    updated_at = unixepoch()
WHERE status = 'completed'
  AND parser_version = ?
  AND EXISTS (
      SELECT 1
      FROM books b
      WHERE b.id = metadata_jobs.book_id
        AND b.available = 1
        AND b.modified = metadata_jobs.modified
        AND b.size = metadata_jobs.size
  )
  AND NOT EXISTS (
      SELECT 1
      FROM book_metadata m
      JOIN book_series_context c
        ON c.book_id = m.book_id
      WHERE m.book_id = metadata_jobs.book_id
        AND m.source_modified = metadata_jobs.modified
        AND m.source_size = metadata_jobs.size
        AND c.source_modified = metadata_jobs.modified
        AND c.source_size = metadata_jobs.size
  )
`, version)

	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
