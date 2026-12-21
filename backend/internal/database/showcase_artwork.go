package database

import (
	"database/sql"
	"fmt"
)

type ShowcaseArtwork struct {
	BookID         string  `json:"bookId"`
	Surface        string  `json:"surface"`
	Source         string  `json:"source"`
	SourcePage     int     `json:"sourcePage"`
	X              float64 `json:"x"`
	Y              float64 `json:"y"`
	Width          float64 `json:"width"`
	Height         float64 `json:"height"`
	ArtworkKey     string  `json:"artworkKey"`
	OriginalKey    string  `json:"-"`
	SourceModified int64   `json:"sourceModified,string"`
	SourceSize     int64   `json:"sourceSize"`
	Revision       int64   `json:"revision"`
	UpdatedAt      int64   `json:"updatedAt"`
}

func migrateShowcaseArtwork(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS book_showcase_artwork (
    book_id TEXT NOT NULL,
    surface TEXT NOT NULL CHECK (
        surface IN ('front', 'spine', 'back')
    ),
    source TEXT NOT NULL CHECK (
        source IN ('archive', 'upload')
    ),
    source_page INTEGER NOT NULL CHECK (source_page >= 1),

    crop_x REAL NOT NULL,
    crop_y REAL NOT NULL,
    crop_width REAL NOT NULL,
    crop_height REAL NOT NULL,

    artwork_key TEXT NOT NULL,
    original_key TEXT NOT NULL DEFAULT '',

    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL CHECK (source_size >= 0),

    revision INTEGER NOT NULL DEFAULT 1 CHECK (revision >= 1),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    PRIMARY KEY (book_id, surface),

    CHECK (crop_x >= 0 AND crop_y >= 0),
    CHECK (crop_width > 0 AND crop_height > 0),
    CHECK (crop_x + crop_width <= 1.000000001),
    CHECK (crop_y + crop_height <= 1.000000001),

    FOREIGN KEY (book_id) REFERENCES books(id)
        ON DELETE CASCADE
);
`)
	return err
}

func validShowcaseSurface(surface string) bool {
	switch surface {
	case "front", "spine", "back":
		return true
	default:
		return false
	}
}

func ValidateShowcaseArtwork(a ShowcaseArtwork) error {
	if !validShowcaseSurface(a.Surface) {
		return fmt.Errorf("invalid showcase surface")
	}

	if a.SourceSize < 0 {
		return fmt.Errorf("invalid source size")
	}

	return ValidateBookArtwork(BookArtwork{
		BookID:      a.BookID,
		Source:      a.Source,
		CropMode:    "custom",
		SourcePage:  a.SourcePage,
		X:           a.X,
		Y:           a.Y,
		Width:       a.Width,
		Height:      a.Height,
		ArtworkKey:  a.ArtworkKey,
		OriginalKey: a.OriginalKey,
	})
}

// SaveShowcaseArtwork publishes an independently generated
// surface image. The caller must verify stored artwork first.
func SaveShowcaseArtwork(db *sql.DB, a ShowcaseArtwork) error {
	if err := ValidateShowcaseArtwork(a); err != nil {
		return err
	}

	result, err := db.Exec(`
INSERT INTO book_showcase_artwork (
    book_id, surface, source, source_page,
    crop_x, crop_y, crop_width, crop_height,
    artwork_key, original_key,
    source_modified, source_size
)
SELECT id, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
FROM books
WHERE id = ? AND available = 1
  AND modified = ? AND size = ?
ON CONFLICT(book_id, surface) DO UPDATE SET
    source = excluded.source,
    source_page = excluded.source_page,
    crop_x = excluded.crop_x,
    crop_y = excluded.crop_y,
    crop_width = excluded.crop_width,
    crop_height = excluded.crop_height,
    artwork_key = excluded.artwork_key,
    original_key = excluded.original_key,
    source_modified = excluded.source_modified,
    source_size = excluded.source_size,
    revision = book_showcase_artwork.revision + 1,
    updated_at = unixepoch()
`,
		a.Surface, a.Source, a.SourcePage,
		a.X, a.Y, a.Width, a.Height,
		a.ArtworkKey, a.OriginalKey,
		a.SourceModified, a.SourceSize,
		a.BookID, a.SourceModified, a.SourceSize,
	)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return sql.ErrNoRows
	}

	return nil
}

func ListShowcaseArtwork(
	db *sql.DB,
	bookID string,
) ([]ShowcaseArtwork, error) {
	result := make([]ShowcaseArtwork, 0, 3)

	rows, err := db.Query(`
SELECT
    a.book_id, a.surface, a.source, a.source_page,
    a.crop_x, a.crop_y, a.crop_width, a.crop_height,
    a.artwork_key, a.original_key,
    a.source_modified, a.source_size,
    a.revision, a.updated_at
FROM book_showcase_artwork a
JOIN books b ON b.id = a.book_id
WHERE a.book_id = ?
  AND b.available = 1
  AND (
      a.source = 'upload'
      OR (
          a.source_modified = b.modified
          AND a.source_size = b.size
      )
  )
ORDER BY CASE a.surface
    WHEN 'front' THEN 1
    WHEN 'spine' THEN 2
    ELSE 3
END
`, bookID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var a ShowcaseArtwork

		if err := rows.Scan(
			&a.BookID, &a.Surface, &a.Source, &a.SourcePage,
			&a.X, &a.Y, &a.Width, &a.Height,
			&a.ArtworkKey, &a.OriginalKey,
			&a.SourceModified, &a.SourceSize,
			&a.Revision, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}

		result = append(result, a)
	}

	return result, rows.Err()
}

func ResetShowcaseArtwork(
	db *sql.DB,
	bookID string,
	surface string,
) error {
	if !validShowcaseSurface(surface) {
		return fmt.Errorf("invalid showcase surface")
	}

	_, err := db.Exec(`
DELETE FROM book_showcase_artwork
WHERE book_id = ? AND surface = ?
`, bookID, surface)

	return err
}

// ResetShowcaseArtworkVerified resets a surface only when
// the current book matches the expected archive fingerprint.
// An absent surface is a successful no-op.
func ResetShowcaseArtworkVerified(
	db *sql.DB,
	bookID string,
	surface string,
	modified int64,
	size int64,
) error {
	if !validShowcaseSurface(surface) {
		return fmt.Errorf("invalid showcase surface")
	}

	if size < 0 {
		return fmt.Errorf("invalid source size")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
DELETE FROM book_showcase_artwork
WHERE book_id = ? AND surface = ?
  AND EXISTS (
      SELECT 1 FROM books
      WHERE id = ?
        AND available = 1
        AND modified = ?
        AND size = ?
  )
`, bookID, surface, bookID, modified, size)

	if err != nil {
		return err
	}

	var exists int

	err = tx.QueryRow(`
SELECT 1 FROM books
WHERE id = ?
  AND available = 1
  AND modified = ?
  AND size = ?
`, bookID, modified, size).Scan(&exists)

	if err != nil {
		return err
	}

	return tx.Commit()
}
