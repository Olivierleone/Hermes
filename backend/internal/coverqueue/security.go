package coverqueue

import (
	"database/sql"
	"fmt"
	"path/filepath"

	"hermes/internal/database"
	"hermes/internal/librarysecurity"
)

// authorizeJob verifies that a claimed cover job still
// belongs to an available book in an authorized library.
//
// Returns the canonical archive path after checking
// library containment and the current source identity.
func authorizeJob(
	db *sql.DB,
	job database.CoverJob,
) (string, error) {
	var root string
	var path string

	err := db.QueryRow(`
SELECT l.root_path, b.path
FROM books b
JOIN libraries l ON l.id = b.library_id
WHERE b.id = ?
  AND b.available = 1
  AND b.modified = ?
  AND b.size = ?
  AND lower(b.format) IN ('cbz', 'cbr')
`, job.BookID, job.Modified, job.Size).Scan(
		&root,
		&path,
	)

	if err != nil {
		return "", err
	}

	allowedRoot, err := librarysecurity.ValidateAllowedRoot(root)
	if err != nil {
		return "", err
	}

	// Reject registered roots redirected since configuration.
	if filepath.Clean(root) != allowedRoot {
		return "", fmt.Errorf("registered library root changed")
	}

	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("absolute archive path required")
	}

	if filepath.Clean(path) != filepath.Clean(job.Path) {
		return "", fmt.Errorf("queued archive path changed")
	}

	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	resolved = filepath.Clean(resolved)

	if !librarysecurity.DirectoryContains(
		allowedRoot, resolved,
	) {
		return "", fmt.Errorf(
			"archive is outside its authorized library",
		)
	}

	return resolved, nil
}

// AuthorizeBookCover verifies that the current book belongs
// to an authorized library and resolves inside its root.
func AuthorizeBookCover(
	db *sql.DB,
	book database.BookRecord,
) error {
	_, err := authorizeJob(db, database.CoverJob{
		BookID:   book.ID,
		Path:     book.Path,
		Modified: book.Modified,
		Size:     book.Size,
	})

	return err
}
