package database

import (
	"database/sql"
	"hermes/internal/scanner"
)

// SyncResult counts discovered, added, changed, unchanged, missing and restored books from a synchronization.
type SyncResult struct {
	Total     int `json:"total"`
	Added     int `json:"added"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Missing   int `json:"missing"`
	Restored  int `json:"restored"`
}

// existingBook holds persisted file identity and availability for comparison against a new scan.
type existingBook struct {
	title     string
	path      string
	format    string
	size      int64
	modified  int64
	available int
}

// SyncLibrary synchronizes a complete single-root scan in one transaction. Skips unchanged records, resets page counts on size or modification changes and marks absent records unavailable without deleting progress. Do not pass a partial scan or another root; absence is evaluated against the entire database. Returns counts and any transaction error.
func SyncLibrary(db *sql.DB, books []scanner.Book) (SyncResult, error) {
	result := SyncResult{Total: len(books)}

	tx, err := db.Begin()
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
SELECT id, title, path, format, size, modified, available
FROM books
`)
	if err != nil {
		return result, err
	}

	existing := make(map[string]existingBook)

	for rows.Next() {
		var id string
		var book existingBook

		if err := rows.Scan(
			&id,
			&book.title,
			&book.path,
			&book.format,
			&book.size,
			&book.modified,
			&book.available,
		); err != nil {
			rows.Close()
			return result, err
		}

		existing[id] = book
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return result, err
	}
	rows.Close()

	upsert, err := tx.Prepare(`
INSERT INTO books (
id, title, path, relative_path,
format, size, modified, available
)
VALUES (?, ?, ?, ?, ?, ?, ?, 1)

ON CONFLICT(id) DO UPDATE SET
title = excluded.title,
path = excluded.path,
relative_path = excluded.relative_path,
format = excluded.format,
page_count = CASE
WHEN books.size != excluded.size
OR books.modified != excluded.modified
THEN 0
ELSE books.page_count
END,
size = excluded.size,
modified = excluded.modified,
available = 1,
updated_at = unixepoch()
`)
	if err != nil {
		return result, err
	}
	defer upsert.Close()

	for _, book := range books {
		old, found := existing[book.ID]

		delete(existing, book.ID)

		if !found {
			result.Added++
		} else if old.available == 0 {
			result.Restored++
		} else if old.size != book.Size ||
			old.modified != book.Modified ||
			old.title != book.Title ||
			old.path != book.Path ||
			old.format != book.Format {

			result.Updated++
		} else {
			result.Unchanged++
			continue
		}

		_, err := upsert.Exec(
			book.ID,
			book.Title,
			book.Path,
			book.RelativePath,
			book.Format,
			book.Size,
			book.Modified,
		)
		if err != nil {
			return result, err
		}
	}

	for id, book := range existing {
		if book.available == 0 {
			continue
		}

		_, err := tx.Exec(`
UPDATE books
SET available = 0,
    updated_at = unixepoch()
WHERE id = ?
`, id)

		if err != nil {
			return result, err
		}

		result.Missing++
	}

	if err := tx.Commit(); err != nil {
		return result, err
	}

	return result, nil
}
