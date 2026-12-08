package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Library represents a registered collection and its current
// number of available books.
type Library struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	RootPath  string `json:"rootPath"`
	Type      string `json:"type"`
	BookCount int    `json:"bookCount"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// normalizeLibraryRoot resolves a directory to its canonical
// absolute path and verifies that the directory exists.
func normalizeLibraryRoot(root string) (string, error) {
	root = strings.TrimSpace(root)

	if root == "" {
		return "", fmt.Errorf("library root is required")
	}

	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}

	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		return "", fmt.Errorf("library root must be a directory")
	}

	return filepath.Clean(resolved), nil
}

// pathContains reports whether candidate is equal to or located
// within parent, using directory boundaries rather than prefixes.
func pathContains(parent, candidate string) bool {
	relative, err := filepath.Rel(parent, candidate)

	if err != nil {
		return false
	}

	return relative == "." ||
		(relative != ".." &&
			!strings.HasPrefix(relative, ".."+string(filepath.Separator)) &&
			!filepath.IsAbs(relative))
}

// rootsOverlap reports whether two library directories are equal
// or nested inside one another.
func rootsOverlap(first, second string) bool {
	return pathContains(first, second) ||
		pathContains(second, first)
}

// validateLibraryRoot checks the requested root against other
// registered libraries. Caller owns the active transaction.
func validateLibraryRoot(
	tx *sql.Tx,
	libraryID string,
	root string,
) error {
	rows, err := tx.Query(`
SELECT name, root_path
FROM libraries
WHERE id != ? AND root_path != ''
`, libraryID)

	if err != nil {
		return err
	}

	defer rows.Close()

	for rows.Next() {
		var name, existingRoot string

		if err := rows.Scan(&name, &existingRoot); err != nil {
			return err
		}

		if rootsOverlap(existingRoot, root) {
			return fmt.Errorf(
				"directory overlaps library %q", name,
			)
		}
	}

	return rows.Err()
}

// ListLibraries returns registered collections with available
// book counts, ordered by name.
func ListLibraries(db *sql.DB) ([]Library, error) {
	result := make([]Library, 0)

	rows, err := db.Query(`
SELECT
    l.id,
    l.name,
    l.root_path,
    l.type,
    COUNT(b.id),
    l.created_at,
    l.updated_at
FROM libraries l
LEFT JOIN books b
    ON b.library_id = l.id AND b.available = 1
GROUP BY l.id
ORDER BY l.name COLLATE NOCASE, l.id
`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var library Library

		if err := rows.Scan(
			&library.ID,
			&library.Name,
			&library.RootPath,
			&library.Type,
			&library.BookCount,
			&library.CreatedAt,
			&library.UpdatedAt,
		); err != nil {
			return nil, err
		}

		result = append(result, library)
	}

	return result, rows.Err()
}

// GetLibrary retrieves a registered collection by its stable ID.
// Returns sql.ErrNoRows when the collection does not exist.
func GetLibrary(db *sql.DB, id string) (Library, error) {
	var library Library

	err := db.QueryRow(`
SELECT
    l.id,
    l.name,
    l.root_path,
    l.type,
    (SELECT COUNT(*) FROM books
     WHERE library_id = l.id AND available = 1),
    l.created_at,
    l.updated_at
FROM libraries l
WHERE l.id = ?
`, id).Scan(
		&library.ID,
		&library.Name,
		&library.RootPath,
		&library.Type,
		&library.BookCount,
		&library.CreatedAt,
		&library.UpdatedAt,
	)

	return library, err
}

// validateLibraryDetails normalizes a library name and type,
// rejecting unsupported collection categories.
func validateLibraryDetails(
	name, libraryType string,
) (string, string, error) {
	name = strings.TrimSpace(name)
	libraryType = strings.ToLower(strings.TrimSpace(libraryType))

	if name == "" || len(name) > 100 {
		return "", "", fmt.Errorf("invalid library name")
	}

	switch libraryType {
	case "comics", "manga", "books", "mixed":
	default:
		return "", "", fmt.Errorf("invalid library type")
	}

	return name, libraryType, nil
}

// CreateLibrary registers an independent collection with a stable,
// randomly generated ID. Does not scan or modify source files.
func CreateLibrary(
	db *sql.DB,
	name, root, libraryType string,
) (Library, error) {
	name, libraryType, err := validateLibraryDetails(
		name, libraryType,
	)

	if err != nil {
		return Library{}, err
	}

	root, err = normalizeLibraryRoot(root)
	if err != nil {
		return Library{}, err
	}

	var randomID [16]byte

	if _, err := rand.Read(randomID[:]); err != nil {
		return Library{}, err
	}

	id := hex.EncodeToString(randomID[:])

	tx, err := db.Begin()
	if err != nil {
		return Library{}, err
	}

	defer tx.Rollback()

	var defaultRoot string

	err = tx.QueryRow(`
SELECT root_path FROM libraries WHERE id = ?
`, DefaultLibraryID).Scan(&defaultRoot)

	if err != nil {
		return Library{}, err
	}

	if defaultRoot == "" {
		return Library{}, fmt.Errorf(
			"configure the original library first",
		)
	}

	if err := validateLibraryRoot(tx, id, root); err != nil {
		return Library{}, err
	}

	_, err = tx.Exec(`
INSERT INTO libraries (id, name, root_path, type)
VALUES (?, ?, ?, ?)
`, id, name, root, libraryType)

	if err != nil {
		return Library{}, err
	}

	if err := tx.Commit(); err != nil {
		return Library{}, err
	}

	return GetLibrary(db, id)
}

// ConfigureLibrary updates a collection's display settings and
// assigns its initial root directory.
//
// Existing configured roots cannot be changed through this function.
// Moving a library requires a separate migration operation to
// preserve book identities and prevent accidental reassignment.
func ConfigureLibrary(
	db *sql.DB,
	id, name, root, libraryType string,
) (Library, error) {
	name, libraryType, err := validateLibraryDetails(
		name, libraryType,
	)

	if err != nil {
		return Library{}, err
	}

	root, err = normalizeLibraryRoot(root)
	if err != nil {
		return Library{}, err
	}

	tx, err := db.Begin()
	if err != nil {
		return Library{}, err
	}

	defer tx.Rollback()

	var existingRoot string

	err = tx.QueryRow(`
SELECT root_path FROM libraries WHERE id = ?
`, id).Scan(&existingRoot)

	if err != nil {
		return Library{}, err
	}

	if existingRoot != "" && existingRoot != root {
		return Library{}, fmt.Errorf(
			"changing an existing library root requires migration",
		)
	}

	if err := validateLibraryRoot(tx, id, root); err != nil {
		return Library{}, err
	}

	// Validate existing file ownership before assigning a root
	// to a migrated collection.
	rows, err := tx.Query(`
SELECT path, relative_path
FROM books
WHERE library_id = ?
`, id)

	if err != nil {
		return Library{}, err
	}

	for rows.Next() {
		var path, relative string

		if err := rows.Scan(&path, &relative); err != nil {
			rows.Close()
			return Library{}, err
		}

		expected := filepath.Join(
			root, filepath.FromSlash(relative),
		)

		if !pathContains(root, path) ||
			filepath.Clean(path) != filepath.Clean(expected) {
			rows.Close()
			return Library{}, fmt.Errorf(
				"root does not match existing library files",
			)
		}
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return Library{}, err
	}

	rows.Close()

	_, err = tx.Exec(`
UPDATE libraries
SET name = ?, root_path = ?, type = ?,
    updated_at = unixepoch()
WHERE id = ?
`, name, root, libraryType, id)

	if err != nil {
		return Library{}, err
	}

	if err := tx.Commit(); err != nil {
		return Library{}, err
	}

	return GetLibrary(db, id)
}
