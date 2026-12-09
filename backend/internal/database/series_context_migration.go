package database

import (
	"database/sql"
	"fmt"
)

// migrateSeriesContext introduces independent storage for
// provisional series identification and numbering hints.
//
// Context remains associated with extracted book metadata.
// These hints do not establish final series membership.
func migrateSeriesContext(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS book_series_context (
    book_id TEXT PRIMARY KEY,

    number_kind TEXT NOT NULL DEFAULT ''
        CHECK(number_kind IN (
            '', 'issue', 'volume', 'chapter', 'annual'
        )),

    folder_name TEXT NOT NULL DEFAULT '',
    folder_path TEXT NOT NULL DEFAULT '',

    series_start_year INTEGER
        CHECK(series_start_year BETWEEN 1 AND 9999),

    series_end_year INTEGER
        CHECK(series_end_year BETWEEN 1 AND 9999),

    run_volume INTEGER
        CHECK(run_volume BETWEEN 1 AND 999999),

    warnings TEXT NOT NULL DEFAULT '[]',

    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,

    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK(
        series_end_year IS NULL
        OR (
            series_start_year IS NOT NULL
            AND series_end_year >= series_start_year
        )
    ),

    FOREIGN KEY(book_id) REFERENCES book_metadata(book_id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_series_context_year
ON book_series_context(series_start_year);

CREATE INDEX IF NOT EXISTS idx_series_context_folder
ON book_series_context(folder_path);
`)

	if err != nil {
		return fmt.Errorf("create series context: %w", err)
	}

	return tx.Commit()
}
