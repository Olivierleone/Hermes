package database

import (
	"database/sql"
	"strings"
)

// BookRecord represents persisted book metadata and reading state. Absolute Path is excluded from JSON; zero page count means unknown and zero current page means no saved progress. Modified is Unix nanoseconds.
type BookRecord struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Path         string `json:"-"`
	RelativePath string `json:"relativePath"`
	Format       string `json:"format"`
	Size         int64  `json:"size"`
	Modified     int64  `json:"modified"`
	PageCount    int    `json:"pageCount"`
	CurrentPage  int    `json:"currentPage"`
	Completed    bool   `json:"completed"`
}

// LibraryResult contains a page of book records, total matching count and applied pagination values.
type LibraryResult struct {
	Books  []BookRecord `json:"books"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

// ListBooks returns available books ordered by case-insensitive title and ID. Search is a title substring, format is optional, and the first optional status selects unread, reading or completed. Defaults to 100 rows, caps at 500 and clamps negative offsets.
func ListBooks(
	db *sql.DB,
	search string,
	format string,
	limit int,
	offset int,
	status ...string,
) (LibraryResult, error) {

	if limit < 1 {
		limit = 100
	}

	if limit > 500 {
		limit = 500
	}

	if offset < 0 {
		offset = 0
	}

	result := LibraryResult{
		Books:  make([]BookRecord, 0),
		Limit:  limit,
		Offset: offset,
	}

	conditions := []string{"available = 1"}
	args := make([]any, 0)

	// Restrict results to the selected library when provided.
	// An empty library ID preserves the global library view.
	if len(status) > 1 && strings.TrimSpace(status[1]) != "" {
		conditions = append(conditions, "library_id = ?")
		args = append(args, strings.TrimSpace(status[1]))
	}

	search = strings.TrimSpace(search)

	if search != "" {
		conditions = append(conditions, "instr(lower(title), lower(?)) > 0")
		args = append(args, search)
	}

	if format != "" {
		conditions = append(conditions, "format = ?")
		args = append(args, strings.ToLower(format))
	}

	if len(status) > 0 {
		switch strings.ToLower(status[0]) {
		case "unread":
			conditions = append(conditions,
				"NOT EXISTS (SELECT 1 FROM reading_progress p WHERE p.book_id = books.id)")
		case "reading":
			conditions = append(conditions,
				"EXISTS (SELECT 1 FROM reading_progress p WHERE p.book_id = books.id AND p.completed = 0)")
		case "completed":
			conditions = append(conditions,
				"EXISTS (SELECT 1 FROM reading_progress p WHERE p.book_id = books.id AND p.completed = 1)")
		}
	}

	where := strings.Join(conditions, " AND ")

	err := db.QueryRow(
		"SELECT COUNT(*) FROM books WHERE "+where,
		args...,
	).Scan(&result.Total)

	if err != nil {
		return result, err
	}

	query := `
SELECT id, title, path, relative_path,
       format, size, modified, page_count,
       COALESCE((SELECT current_page FROM reading_progress
                 WHERE book_id = books.id), 0),
       COALESCE((SELECT completed FROM reading_progress
                 WHERE book_id = books.id), 0)
FROM books
WHERE ` + where + `
ORDER BY title COLLATE NOCASE, id
LIMIT ? OFFSET ?
`

	args = append(args, limit, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var book BookRecord

		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Path,
			&book.RelativePath,
			&book.Format,
			&book.Size,
			&book.Modified,
			&book.PageCount,
			&book.CurrentPage,
			&book.Completed,
		)

		if err != nil {
			return result, err
		}

		result.Books = append(result.Books, book)
	}

	return result, rows.Err()
}

// GetBook returns one available book by ID with progress fields, or sql.ErrNoRows if absent or unavailable.
func GetBook(db *sql.DB, id string) (BookRecord, error) {
	var book BookRecord

	err := db.QueryRow(`
SELECT id, title, path, relative_path,
       format, size, modified, page_count,
       COALESCE((SELECT current_page FROM reading_progress
                 WHERE book_id = books.id), 0),
       COALESCE((SELECT completed FROM reading_progress
                 WHERE book_id = books.id), 0)
FROM books
WHERE id = ? AND available = 1
`, id).Scan(
		&book.ID,
		&book.Title,
		&book.Path,
		&book.RelativePath,
		&book.Format,
		&book.Size,
		&book.Modified,
		&book.PageCount,
		&book.CurrentPage,
		&book.Completed,
	)

	return book, err
}

// UpdatePageCount persists the supplied page count for a book ID and returns the database write error.
func UpdatePageCount(db *sql.DB, id string, count int) error {
	_, err := db.Exec(`
UPDATE books
SET page_count = ?
WHERE id = ?
AND page_count != ?
`, count, id, count)

	return err
}
