package coverqueue

import (
	"database/sql"

	"hermes/internal/database"
	"hermes/internal/librarysecurity"
)

// authorizeJob verifies that a claimed cover job still
// belongs to an available book in an authorized library.
func authorizeJob(
	db *sql.DB,
	job database.CoverJob,
) (librarysecurity.AuthorizedArchive, error) {
	authorized, err := librarysecurity.AuthorizeArchive(
		db,
		database.BookRecord{
			ID:       job.BookID,
			Path:     job.Path,
			Modified: job.Modified,
			Size:     job.Size,
		},
	)

	return authorized, err
}

// AuthorizeBookCover verifies that the current book belongs
// to an authorized library and resolves inside its root.
func AuthorizeBookCover(
	db *sql.DB,
	book database.BookRecord,
) error {
	_, err := librarysecurity.AuthorizeArchive(db, book)

	return err
}
