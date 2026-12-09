package database

import (
	"database/sql"
	"fmt"
)

// migrateCustomArtwork creates persistent artwork preferences
// independently of automatically generated cover thumbnails.
func migrateCustomArtwork(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS book_artwork (
    book_id TEXT PRIMARY KEY,

    source TEXT NOT NULL CHECK (
        source IN ('archive', 'upload')
    ),

    crop_mode TEXT NOT NULL CHECK (
        crop_mode IN (
            'original', 'smart', 'left',
            'right', 'center', 'custom'
        )
    ),

    crop_x REAL NOT NULL DEFAULT 0,
    crop_y REAL NOT NULL DEFAULT 0,
    crop_width REAL NOT NULL DEFAULT 1,
    crop_height REAL NOT NULL DEFAULT 1,

    source_page INTEGER NOT NULL DEFAULT 1
        CHECK (source_page >= 1),

    artwork_key TEXT NOT NULL,
    revision INTEGER NOT NULL DEFAULT 1
        CHECK (revision >= 1),

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK (crop_x >= 0 AND crop_y >= 0),
    CHECK (crop_width > 0 AND crop_height > 0),
    CHECK (crop_x + crop_width <= 1.000000001),
    CHECK (crop_y + crop_height <= 1.000000001),

    FOREIGN KEY(book_id) REFERENCES books(id)
        ON DELETE CASCADE
);
`)

	if err != nil {
		return fmt.Errorf("create custom artwork: %w", err)
	}

	return nil
}
