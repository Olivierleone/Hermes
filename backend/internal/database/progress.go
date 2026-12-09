package database

import (
	"database/sql"
	"errors"
	"fmt"
)

// ReadingProgress represents a single book reading position (one-based), completion flag and Unix update timestamp.
type ReadingProgress struct {
	BookID      string `json:"bookId"`
	CurrentPage int    `json:"currentPage"`
	Completed   bool   `json:"completed"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// GetProgress returns saved progress for bookID, or page one and incomplete when no row exists. Does not independently verify book existence.
func GetProgress(db *sql.DB, bookID string) (ReadingProgress, error) {
	progress := ReadingProgress{
		BookID:      bookID,
		CurrentPage: 1,
	}

	err := db.QueryRow(`
SELECT current_page, completed, updated_at
FROM reading_progress
WHERE book_id = ?
`, bookID).Scan(
		&progress.CurrentPage,
		&progress.Completed,
		&progress.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return progress, nil
	}

	return progress, err
}

// SaveProgress upserts a one-based page and completion flag for an available book. Rejects nonpositive pages and pages beyond a known page count; returns lookup, validation or write errors.
func SaveProgress(
	db *sql.DB,
	bookID string,
	page int,
	completed bool,
) error {
	book, err := GetBook(db, bookID)
	if err != nil {
		return err
	}

	if page < 1 {
		return fmt.Errorf("invalid page number")
	}

	if book.PageCount > 0 && page > book.PageCount {
		return fmt.Errorf("page exceeds book length")
	}

	_, err = db.Exec(`
INSERT INTO reading_progress (
book_id,
current_page,
completed,
updated_at
)
VALUES (?, ?, ?, unixepoch())
ON CONFLICT(book_id) DO UPDATE SET
current_page = excluded.current_page,
completed = MAX(reading_progress.completed, excluded.completed),
updated_at = unixepoch()
`, bookID, page, completed)

	return err
}

// MarkCompleted marks a book completed at its known last page, or page one if its length is unknown.
func MarkCompleted(db *sql.DB, bookID string) error {
	book, err := GetBook(db, bookID)
	if err != nil {
		return err
	}

	page := book.PageCount
	if page < 1 {
		page = 1
	}

	return SaveProgress(db, bookID, page, true)
}

// ResetProgress deletes the progress row for bookID; a missing row is not an error.
func ResetProgress(db *sql.DB, bookID string) error {
	_, err := db.Exec(`
DELETE FROM reading_progress
WHERE book_id = ?
`, bookID)

	return err
}
