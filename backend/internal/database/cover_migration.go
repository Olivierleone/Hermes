package database

import "database/sql"

// migrateCoverJobs creates persistent cover generation jobs.
//
// Each job is identified by its book ID, source modification
// time and source size. Changed archives receive new jobs,
// while repeated requests for unchanged archives are deduplicated.
//
// Existing library records and reading progress are unaffected.
func migrateCoverJobs(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS cover_jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id TEXT NOT NULL,
    modified INTEGER NOT NULL,
    size INTEGER NOT NULL,

    status TEXT NOT NULL DEFAULT 'pending'
        CHECK(status IN (
            'pending',
            'running',
            'completed',
            'failed'
        )),

    priority INTEGER NOT NULL DEFAULT 0,
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    started_at INTEGER,
    completed_at INTEGER,

    UNIQUE(book_id, modified, size),

    FOREIGN KEY(book_id) REFERENCES books(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cover_jobs_pending
ON cover_jobs(status, priority DESC, id ASC);

CREATE INDEX IF NOT EXISTS idx_cover_jobs_book
ON cover_jobs(book_id);
`)
	if err != nil {
		return err
	}

	return tx.Commit()
}
