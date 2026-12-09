package database

import (
	"database/sql"
	"fmt"
)

// migrateReadingTimelines creates persistent cross-series
// reading orders independently of automatic series membership.
func migrateReadingTimelines(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS reading_timelines (
    id TEXT PRIMARY KEY,

    name TEXT NOT NULL
        CHECK (length(trim(name)) BETWEEN 1 AND 200),

    description TEXT NOT NULL DEFAULT ''
        CHECK (length(description) <= 10000),

    publisher TEXT NOT NULL DEFAULT '',

    kind TEXT NOT NULL DEFAULT 'custom'
        CHECK (kind IN (
            'custom',
            'story_arc',
            'crossover',
            'chronological'
        )),

    source TEXT NOT NULL DEFAULT 'manual'
        CHECK (source IN (
            'manual',
            'metadata',
            'imported'
        )),

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE INDEX IF NOT EXISTS idx_reading_timelines_name
ON reading_timelines(name COLLATE NOCASE);

CREATE TABLE IF NOT EXISTS reading_timeline_entries (
    id TEXT PRIMARY KEY,

    timeline_id TEXT NOT NULL,

    book_id TEXT,

    position INTEGER NOT NULL
        CHECK (position >= 0),

    title TEXT NOT NULL
        CHECK (length(trim(title)) BETWEEN 1 AND 500),

    series_name TEXT NOT NULL DEFAULT '',
    issue_number TEXT NOT NULL DEFAULT '',
    publisher TEXT NOT NULL DEFAULT '',

    publication_year INTEGER
        CHECK (publication_year BETWEEN 1 AND 9999),

    notes TEXT NOT NULL DEFAULT ''
        CHECK (length(notes) <= 10000),

    optional INTEGER NOT NULL DEFAULT 0
        CHECK (optional IN (0, 1)),

    added_at INTEGER NOT NULL DEFAULT (unixepoch()),

    UNIQUE(timeline_id, position),

    FOREIGN KEY(timeline_id)
        REFERENCES reading_timelines(id)
        ON DELETE CASCADE,

    FOREIGN KEY(book_id)
        REFERENCES books(id)
        ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_timeline_entries_book
ON reading_timeline_entries(book_id);
`)

	if err != nil {
		return fmt.Errorf("create reading timeline storage: %w", err)
	}

	return tx.Commit()
}
