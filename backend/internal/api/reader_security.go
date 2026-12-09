package api

import (
	"log"
	"net/http"

	"hermes/internal/database"
	"hermes/internal/librarysecurity"
)

// authorizeReaderArchive validates current library permissions
// and source identity before accessing the archive cache.
//
// Authorization is checked on every reader request, including
// requests for previously indexed archives.
func (a *API) authorizeReaderArchive(
	w http.ResponseWriter,
	book database.BookRecord,
) (string, bool) {
	authorized, err := librarysecurity.AuthorizeArchive(
		a.db, book,
	)

	if err != nil {
		log.Printf("Reader authorization: %v", err)

		w.Header().Set("Cache-Control", "no-store")

		writeError(
			w, http.StatusForbidden,
			"Archive source unavailable or unauthorized",
		)

		return "", false
	}

	if err := librarysecurity.ValidateArchiveSource(
		authorized.Path,
		book.Modified,
		book.Size,
	); err != nil {
		log.Printf("Reader source validation: %v", err)

		w.Header().Set("Cache-Control", "no-store")

		writeError(
			w, http.StatusConflict,
			"Archive source changed; rescan the library",
		)

		return "", false
	}

	return authorized.Path, true
}
