package database

import (
	"database/sql"
	"fmt"
)

// migrateMetadataOverrides creates persistent user-defined
// metadata corrections independently of extracted metadata.
//
// NULL fields inherit automatic metadata. Overrides remain
// associated with stable book IDs across rescans.
func migrateMetadataOverrides(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS book_metadata_overrides (
    book_id TEXT PRIMARY KEY,

    title TEXT,
    series TEXT,
    number TEXT,
    number_kind TEXT CHECK (
        number_kind IN ('', 'issue', 'volume', 'chapter', 'annual')
    ),

    volume INTEGER CHECK (volume >= 0),
    year INTEGER CHECK (year BETWEEN 1 AND 9999),

    publisher TEXT,
    imprint TEXT,

    writer TEXT,
    penciller TEXT,
    inker TEXT,
    colorist TEXT,
    letterer TEXT,
    cover_artist TEXT,
    editor TEXT,

    genre TEXT,
    summary TEXT,
    characters TEXT,
    teams TEXT,
    story_arc TEXT,

    language TEXT,
    manga TEXT,
    age_rating TEXT,

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(book_id) REFERENCES books(id)
        ON DELETE CASCADE
);
`)

	if err != nil {
		return fmt.Errorf("create metadata overrides: %w", err)
	}

	return nil
}
