package database

import (
	"database/sql"
	"strings"
)

type BookRecord struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Path         string `json:"-"`
	RelativePath string `json:"relativePath"`
	Format       string `json:"format"`
	Size         int64  `json:"size"`
	Modified     int64  `json:"modified"`
	PageCount    int    `json:"pageCount"`
}

type LibraryResult struct {
	Books  []BookRecord `json:"books"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

func ListBooks(
	db *sql.DB,
	search string,
	format string,
	limit int,
	offset int,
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

	search = strings.TrimSpace(search)

	if search != "" {
		conditions = append(conditions, "instr(lower(title), lower(?)) > 0")
		args = append(args, search)
	}

	if format != "" {
		conditions = append(conditions, "format = ?")
		args = append(args, strings.ToLower(format))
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
       format, size, modified, page_count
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
		)

		if err != nil {
			return result, err
		}

		result.Books = append(result.Books, book)
	}

	return result, rows.Err()
}

func GetBook(db *sql.DB, id string) (BookRecord, error) {
	var book BookRecord

	err := db.QueryRow(`
SELECT id, title, path, relative_path,
       format, size, modified, page_count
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
	)

	return book, err
}

func UpdatePageCount(db *sql.DB, id string, count int) error {
	_, err := db.Exec(`
UPDATE books
SET page_count = ?
WHERE id = ?
AND page_count != ?
`, count, id, count)

	return err
}
