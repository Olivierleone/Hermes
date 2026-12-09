package database

import (
	"database/sql"
	"fmt"
)

// migrateBookMetadata introduces independent metadata storage
// without modifying existing archive identities or reading progress.
//
// Extracted metadata remains associated with its source archive
// identity so changed files can be detected and refreshed.
func migrateBookMetadata(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS book_metadata (
    book_id TEXT PRIMARY KEY,

    title TEXT NOT NULL DEFAULT '',
    series TEXT NOT NULL DEFAULT '',
    number TEXT NOT NULL DEFAULT '',
    volume INTEGER,

    year INTEGER,
    month INTEGER,
    day INTEGER,

    publisher TEXT NOT NULL DEFAULT '',
    imprint TEXT NOT NULL DEFAULT '',

    writer TEXT NOT NULL DEFAULT '',
    penciller TEXT NOT NULL DEFAULT '',
    inker TEXT NOT NULL DEFAULT '',
    colorist TEXT NOT NULL DEFAULT '',
    letterer TEXT NOT NULL DEFAULT '',
    cover_artist TEXT NOT NULL DEFAULT '',
    editor TEXT NOT NULL DEFAULT '',

    genre TEXT NOT NULL DEFAULT '',
    summary TEXT NOT NULL DEFAULT '',
    characters TEXT NOT NULL DEFAULT '',
    teams TEXT NOT NULL DEFAULT '',
    story_arc TEXT NOT NULL DEFAULT '',

    language TEXT NOT NULL DEFAULT '',
    manga TEXT NOT NULL DEFAULT '',
    age_rating TEXT NOT NULL DEFAULT '',

    source TEXT NOT NULL DEFAULT 'filename'
        CHECK(source IN ('filename', 'comicinfo')),

    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,

    extracted_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(book_id) REFERENCES books(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_metadata_series
ON book_metadata(series COLLATE NOCASE, volume, year);

CREATE INDEX IF NOT EXISTS idx_metadata_publisher
ON book_metadata(publisher COLLATE NOCASE);

CREATE INDEX IF NOT EXISTS idx_metadata_year
ON book_metadata(year);
`)

	if err != nil {
		return fmt.Errorf("create book metadata: %w", err)
	}

	return tx.Commit()
}
