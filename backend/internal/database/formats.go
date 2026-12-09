package database

import "database/sql"

// ListAvailableFormats returns distinct formats from
// available books in the selected library.
//
// An empty library ID includes all registered libraries.
func ListAvailableFormats(
	db *sql.DB,
	libraryID string,
) ([]string, error) {
	formats := make([]string, 0)

	query := `
SELECT DISTINCT lower(format)
FROM books
WHERE available = 1
  AND trim(format) != ''
`

	args := make([]any, 0, 1)

	if libraryID != "" {
		query += " AND library_id = ?"
		args = append(args, libraryID)
	}

	query += " ORDER BY lower(format)"

	rows, err := db.Query(query, args...)
	if err != nil {
		return formats, err
	}

	defer rows.Close()

	for rows.Next() {
		var format string

		if err := rows.Scan(&format); err != nil {
			return formats, err
		}

		formats = append(formats, format)
	}

	return formats, rows.Err()
}
