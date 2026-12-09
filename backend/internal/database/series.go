package database

import (
	"database/sql"
	"fmt"
	"strings"
)

// SeriesRecord represents a persistent series within
// a specific library.
type SeriesRecord struct {
	ID        string `json:"id"`
	LibraryID string `json:"libraryId"`
	Name      string `json:"name"`
	Publisher string `json:"publisher"`
	StartYear *int   `json:"startYear"`
	RunVolume *int   `json:"runVolume"`
}

// AssignBookToSeries atomically creates or updates a series
// and assigns a current book to that series.
//
// Stale metadata, unavailable archives and cross-library
// assignments are rejected.
func AssignBookToSeries(
	db *sql.DB,
	series SeriesRecord,
	bookID string,
	modified int64,
	size int64,
) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if err := assignBookToSeries(
		tx, series, bookID, modified, size,
	); err != nil {
		return err
	}

	return tx.Commit()
}

// assignBookToSeries assigns a current book using an
// existing transaction so related metadata can be saved
// atomically with its series membership.
func assignBookToSeries(
	tx *sql.Tx,
	series SeriesRecord,
	bookID string,
	modified int64,
	size int64,
) error {
	if strings.TrimSpace(series.ID) == "" ||
		strings.TrimSpace(series.LibraryID) == "" ||
		strings.TrimSpace(series.Name) == "" {
		return fmt.Errorf("incomplete series identity")
	}

	var valid bool

	err := tx.QueryRow(`
SELECT EXISTS (
    SELECT 1
    FROM books b
    JOIN book_metadata m ON m.book_id = b.id
    JOIN book_series_context c ON c.book_id = b.id
    WHERE b.id = ?
      AND b.library_id = ?
      AND b.available = 1
      AND b.modified = ?
      AND b.size = ?
      AND m.source_modified = b.modified
      AND m.source_size = b.size
      AND c.source_modified = b.modified
      AND c.source_size = b.size
)
`,
		bookID,
		series.LibraryID,
		modified,
		size,
	).Scan(&valid)

	if err != nil {
		return err
	}

	if !valid {
		return fmt.Errorf(
			"book metadata is stale or unavailable",
		)
	}

	result, err := tx.Exec(`
INSERT INTO series (
    id, library_id, name,
    publisher, start_year, run_volume
)
VALUES (?, ?, ?, ?, ?, ?)

ON CONFLICT(id) DO UPDATE SET
    name = excluded.name,
    publisher = CASE
        WHEN excluded.publisher != ''
        THEN excluded.publisher
        ELSE series.publisher
    END,
    start_year = excluded.start_year,
    run_volume = excluded.run_volume,
    updated_at = unixepoch()
WHERE series.library_id = excluded.library_id
`,
		series.ID,
		series.LibraryID,
		series.Name,
		series.Publisher,
		series.StartYear,
		series.RunVolume,
	)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return fmt.Errorf("series library mismatch")
	}

	_, err = tx.Exec(`
INSERT INTO series_books (
    book_id, series_id,
    source_modified, source_size
)
VALUES (?, ?, ?, ?)

ON CONFLICT(book_id) DO UPDATE SET
    series_id = excluded.series_id,
    source_modified = excluded.source_modified,
    source_size = excluded.source_size,
    added_at = CASE
        WHEN series_books.series_id = excluded.series_id
        THEN series_books.added_at
        ELSE unixepoch()
    END
`,
		bookID,
		series.ID,
		modified,
		size,
	)

	if err != nil {
		return err
	}

	return nil
}

// GetBookSeries retrieves a book's current series membership.
//
// Membership associated with unavailable or modified
// archives is excluded until refreshed.
func GetBookSeries(
	db *sql.DB,
	bookID string,
) (SeriesRecord, error) {
	var series SeriesRecord

	err := db.QueryRow(`
SELECT
    s.id,
    s.library_id,
    s.name,
    s.publisher,
    s.start_year,
    s.run_volume
FROM series_books sb
JOIN series s ON s.id = sb.series_id
JOIN books b ON b.id = sb.book_id
JOIN book_metadata m ON m.book_id = b.id
JOIN book_series_context c ON c.book_id = b.id
WHERE sb.book_id = ?
  AND b.available = 1
  AND b.library_id = s.library_id
  AND sb.source_modified = b.modified
  AND sb.source_size = b.size
  AND m.source_modified = b.modified
  AND m.source_size = b.size
  AND c.source_modified = b.modified
  AND c.source_size = b.size
`, bookID).Scan(
		&series.ID,
		&series.LibraryID,
		&series.Name,
		&series.Publisher,
		&series.StartYear,
		&series.RunVolume,
	)

	return series, err
}
