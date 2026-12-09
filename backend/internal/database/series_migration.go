package database

import (
	"database/sql"
	"fmt"
)

// migrateSeries introduces persistent series records
// and book membership without changing archive identities
// or existing reading progress.
func migrateSeries(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS series (
    id TEXT PRIMARY KEY,
    library_id TEXT NOT NULL,

    name TEXT NOT NULL,
    publisher TEXT NOT NULL DEFAULT '',

    start_year INTEGER
        CHECK(start_year BETWEEN 1 AND 9999),

    run_volume INTEGER
        CHECK(run_volume BETWEEN 1 AND 999999),

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(library_id) REFERENCES libraries(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_series_library
ON series(library_id, name COLLATE NOCASE);

CREATE TABLE IF NOT EXISTS series_books (
    book_id TEXT PRIMARY KEY,
    series_id TEXT NOT NULL,

    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,

    added_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(book_id) REFERENCES books(id)
        ON DELETE CASCADE,

    FOREIGN KEY(series_id) REFERENCES series(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_series_books_series
ON series_books(series_id);

CREATE TRIGGER IF NOT EXISTS trg_series_book_library_insert
BEFORE INSERT ON series_books
WHEN NOT EXISTS (
    SELECT 1
    FROM books b
    JOIN series s ON s.library_id = b.library_id
    WHERE b.id = NEW.book_id
      AND s.id = NEW.series_id
)
BEGIN
    SELECT RAISE(ABORT, 'series library mismatch');
END;

CREATE TRIGGER IF NOT EXISTS trg_series_book_library_update
BEFORE UPDATE ON series_books
WHEN NOT EXISTS (
    SELECT 1
    FROM books b
    JOIN series s ON s.library_id = b.library_id
    WHERE b.id = NEW.book_id
      AND s.id = NEW.series_id
)
BEGIN
    SELECT RAISE(ABORT, 'series library mismatch');
END;
`)

	if err != nil {
		return fmt.Errorf("create series storage: %w", err)
	}

	return tx.Commit()
}
