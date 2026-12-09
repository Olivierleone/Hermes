package database

import (
	"database/sql"
	"fmt"
)

// migrateMetadataJobs introduces persistent metadata
// extraction jobs associated with archive identities
// and extraction algorithm versions.
func migrateMetadataJobs(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS metadata_jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    book_id TEXT NOT NULL,
    modified INTEGER NOT NULL,
    size INTEGER NOT NULL,

    parser_version INTEGER NOT NULL
        CHECK(parser_version > 0),

    status TEXT NOT NULL DEFAULT 'pending'
        CHECK(status IN (
            'pending',
            'running',
            'completed',
            'failed'
        )),

    attempts INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    started_at INTEGER,
    completed_at INTEGER,

    UNIQUE(book_id, modified, size, parser_version),

    FOREIGN KEY(book_id) REFERENCES books(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_metadata_jobs_pending
ON metadata_jobs(parser_version, status, id);

CREATE INDEX IF NOT EXISTS idx_metadata_jobs_book
ON metadata_jobs(book_id);
`)

	if err != nil {
		return fmt.Errorf("create metadata jobs: %w", err)
	}

	return tx.Commit()
}
