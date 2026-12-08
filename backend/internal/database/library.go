package database

import (
	"database/sql"
	"fmt"
	"hermes/internal/scanner"
)

// SyncResult summarizes changes made during a library scan.
type SyncResult struct {
	Total     int `json:"total"`
	Added     int `json:"added"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Missing   int `json:"missing"`
	Restored  int `json:"restored"`
}

// existingBook stores persisted metadata for scan comparison.
type existingBook struct {
	title        string
	path         string
	relativePath string
	format       string
	size         int64
	modified     int64
	available    int
}

// SyncLibrary preserves compatibility with the original importer
// by synchronizing only the default library.
func SyncLibrary(db *sql.DB, books []scanner.Book) (SyncResult, error) {
	return SyncLibraryByID(db, DefaultLibraryID, books)
}

// SyncLibraryByID synchronizes a complete scan of one library.
//
// All modifications occur within a transaction. Missing books
// are marked unavailable rather than deleted, preserving their
// reading progress and existing identities.
//
// Empty scans are rejected to protect against unavailable storage.
// Conflicting file ownership and invalid book IDs abort the scan.
//
// Callers must supply a complete scan from the configured root.
func SyncLibraryByID(
	db *sql.DB,
	libraryID string,
	books []scanner.Book,
) (SyncResult, error) {
	result := SyncResult{Total: len(books)}

	if libraryID == "" {
		return result, fmt.Errorf("library ID is required")
	}

	if len(books) == 0 {
		return result, fmt.Errorf("empty library scan rejected for safety")
	}

	tx, err := db.Begin()
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	var registeredID string

	err = tx.QueryRow(`
SELECT id FROM libraries WHERE id = ?
`, libraryID).Scan(&registeredID)

	if err != nil {
		return result, fmt.Errorf("library lookup: %w", err)
	}

	rows, err := tx.Query(`
SELECT id, title, path, relative_path,
       format, size, modified, available
FROM books
WHERE library_id = ?
`, libraryID)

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
			&book.relativePath,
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
format, size, modified, available, library_id
)
VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)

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
WHERE books.library_id = excluded.library_id
`)
	if err != nil {
		return result, err
	}
	defer upsert.Close()

	seen := make(map[string]bool)

	for _, book := range books {
		expectedID := scanner.BookID(
			libraryID,
			book.RelativePath,
		)

		if book.ID != expectedID {
			return result, fmt.Errorf(
				"invalid book identity: %s",
				book.RelativePath,
			)
		}

		if seen[book.ID] {
			return result, fmt.Errorf(
				"duplicate book identity: %s",
				book.ID,
			)
		}

		seen[book.ID] = true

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
			old.relativePath != book.RelativePath ||
			old.format != book.Format {

			result.Updated++
		} else {
			result.Unchanged++
			continue
		}

		var owner string

		err := tx.QueryRow(`
SELECT library_id FROM books
WHERE (path = ? OR id = ?) AND library_id != ?
LIMIT 1
`, book.Path, book.ID, libraryID).Scan(&owner)

		if err == nil {
			return result, fmt.Errorf(
				"book belongs to another library: %s",
				owner,
			)
		}

		if err != sql.ErrNoRows {
			return result, err
		}

		_, err = upsert.Exec(
			book.ID,
			book.Title,
			book.Path,
			book.RelativePath,
			book.Format,
			book.Size,
			book.Modified,
			libraryID,
		)

		if err != nil {
			return result, err
		}
	}

	// Only books owned by this library can become unavailable.
	for id, book := range existing {
		if book.available == 0 {
			continue
		}

		_, err := tx.Exec(`
UPDATE books
SET available = 0,
    updated_at = unixepoch()
WHERE id = ? AND library_id = ?
`, id, libraryID)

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
