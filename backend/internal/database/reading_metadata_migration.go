package database

import (
	"database/sql"
	"fmt"
)

// migrateReadingMetadata creates storage for embedded
// reading-order hints and external metadata references.
func migrateReadingMetadata(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS book_reading_metadata (
    book_id TEXT PRIMARY KEY,

    alternate_series TEXT NOT NULL DEFAULT '',
    alternate_number TEXT NOT NULL DEFAULT '',
    alternate_count INTEGER,

    story_arc_number TEXT NOT NULL DEFAULT '',
    series_group TEXT NOT NULL DEFAULT '',
    web_reference TEXT NOT NULL DEFAULT '',

    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,

    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK (
        alternate_count IS NULL OR
        alternate_count BETWEEN 1 AND 100000
    ),

    FOREIGN KEY(book_id)
        REFERENCES books(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_reading_metadata_alternate
ON book_reading_metadata(alternate_series COLLATE NOCASE);

CREATE INDEX IF NOT EXISTS idx_reading_metadata_group
ON book_reading_metadata(series_group COLLATE NOCASE);
`)

	if err != nil {
		return fmt.Errorf("create reading metadata: %w", err)
	}

	return nil
}
