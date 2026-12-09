package database

import (
	"database/sql"
	"fmt"
	"math"
	"regexp"
)

// BookArtwork describes persistent custom cover artwork
// and its normalized crop selection.
type BookArtwork struct {
	BookID      string  `json:"bookId"`
	Source      string  `json:"source"`
	CropMode    string  `json:"cropMode"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	SourcePage  int     `json:"sourcePage"`
	ArtworkKey  string  `json:"artworkKey"`
	OriginalKey string  `json:"-"`
	Revision    int64   `json:"revision"`
	UpdatedAt   int64   `json:"updatedAt"`
}

// artworkKeyPattern restricts artwork identifiers to
// generated hexadecimal keys rather than filesystem paths.
var artworkKeyPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ValidateBookArtwork rejects invalid artwork preferences.
func ValidateBookArtwork(a BookArtwork) error {
	if a.BookID == "" {
		return fmt.Errorf("book ID is required")
	}

	switch a.Source {
	case "archive":
		if a.OriginalKey != "" {
			return fmt.Errorf("archive artwork cannot reference an upload")
		}
	case "upload":
		if !artworkKeyPattern.MatchString(a.OriginalKey) {
			return fmt.Errorf("invalid original artwork key")
		}
	default:
		return fmt.Errorf("invalid artwork source")
	}

	switch a.CropMode {
	case "original", "smart", "left", "right", "center", "custom":
	default:
		return fmt.Errorf("invalid crop mode")
	}

	for _, value := range []float64{
		a.X, a.Y, a.Width, a.Height,
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("invalid crop coordinates")
		}
	}

	if a.X < 0 || a.Y < 0 ||
		a.Width <= 0 || a.Height <= 0 ||
		a.X+a.Width > 1.000000001 ||
		a.Y+a.Height > 1.000000001 {
		return fmt.Errorf("invalid crop bounds")
	}

	if a.SourcePage < 1 {
		return fmt.Errorf("invalid source page")
	}

	if !artworkKeyPattern.MatchString(a.ArtworkKey) {
		return fmt.Errorf("invalid artwork key")
	}

	return nil
}

// SaveBookArtwork publishes preferences for a successfully
// generated custom cover and increments its revision.
//
// The caller must generate and verify the artwork file before
// publishing its database record.
func SaveBookArtwork(db *sql.DB, a BookArtwork) error {
	if err := ValidateBookArtwork(a); err != nil {
		return err
	}

	result, err := db.Exec(`
INSERT INTO book_artwork (
    book_id, source, crop_mode,
    crop_x, crop_y, crop_width, crop_height,
    source_page, artwork_key, original_key
)
SELECT id, ?, ?, ?, ?, ?, ?, ?, ?, ?
FROM books
WHERE id = ? AND available = 1
ON CONFLICT(book_id) DO UPDATE SET
    source = excluded.source,
    crop_mode = excluded.crop_mode,
    crop_x = excluded.crop_x,
    crop_y = excluded.crop_y,
    crop_width = excluded.crop_width,
    crop_height = excluded.crop_height,
    source_page = excluded.source_page,
    artwork_key = excluded.artwork_key,
    original_key = excluded.original_key,
    revision = book_artwork.revision + 1,
    updated_at = unixepoch()
`,
		a.Source,
		a.CropMode,
		a.X,
		a.Y,
		a.Width,
		a.Height,
		a.SourcePage,
		a.ArtworkKey,
		a.OriginalKey,
		a.BookID,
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

// GetBookArtwork retrieves persistent custom artwork
// for an available book.
func GetBookArtwork(
	db *sql.DB,
	bookID string,
) (BookArtwork, error) {
	var a BookArtwork

	err := db.QueryRow(`
SELECT
    a.book_id, a.source, a.crop_mode,
    a.crop_x, a.crop_y, a.crop_width, a.crop_height,
    a.source_page, a.artwork_key, a.original_key, a.revision,
    a.updated_at
FROM book_artwork a
JOIN books b ON b.id = a.book_id
WHERE a.book_id = ?
  AND b.available = 1
`, bookID).Scan(
		&a.BookID,
		&a.Source,
		&a.CropMode,
		&a.X,
		&a.Y,
		&a.Width,
		&a.Height,
		&a.SourcePage,
		&a.ArtworkKey,
		&a.OriginalKey,
		&a.Revision,
		&a.UpdatedAt,
	)

	return a, err
}

// ResetBookArtwork removes the custom artwork preference.
// Original archives and generated default covers are untouched.
func ResetBookArtwork(db *sql.DB, bookID string) error {
	_, err := db.Exec(`
DELETE FROM book_artwork
WHERE book_id = ?
`, bookID)

	return err
}
