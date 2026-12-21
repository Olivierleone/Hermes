package api

import (
	"errors"
	"hermes/internal/database"
	"net/http"
	"strconv"
)

// confirmCollectionFamily is an explicit administrative
// metadata operation, not automatic recognition acceptance.
func (a *API) confirmCollectionFamily(
	w http.ResponseWriter,
	r *http.Request,
) {
	if identity(r).Role != "admin" {
		writeError(w, 403, "Administrator required")
		return
	}

	if a.offlineProvider == nil {
		writeError(w, 503, "Offline catalog unavailable")
		return
	}

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	var kind string

	if a.db.QueryRowContext(r.Context(), `
        SELECT l.type FROM libraries l
        JOIN books b ON b.library_id=l.id
        WHERE b.id=?
    `, book.ID).Scan(&kind) != nil || kind != "comics" {
		writeError(w, 400, "Comic library required")
		return
	}

	if _, ok := a.authorizeReaderArchive(w, book); !ok {
		return
	}

	var body struct {
		EditionID int64  `json:"editionId"`
		Modified  string `json:"modified"`
		Size      int64  `json:"size"`
	}

	if !decodeAuth(w, r, &body) {
		return
	}

	if body.EditionID < 1 ||
		body.Modified != strconv.FormatInt(book.Modified, 10) ||
		body.Size != book.Size {
		writeError(w, 409, "Collection source or identity changed")
		return
	}

	result, err := a.offlineProvider.ConfirmCollectionFamily(
		r.Context(), a.db, book.ID, body.EditionID,
	)

	if errors.Is(err, database.ErrCollectedEditionExists) {
		writeError(w, 409, "Collection contents already exist")
		return
	}

	if err != nil {
		writeError(w, 503, "Unable to confirm collection")
		return
	}

	if result.Status != "saved" {
		writeError(w, 409, "Collection candidate changed or contents unavailable")
		return
	}

	writeJSON(w, 200, map[string]any{
		"status":    "saved",
		"editionId": result.EditionID,
		"issues":    result.WholeIssues,
	})
}

func (a *API) collectionIdentity(
	w http.ResponseWriter,
	r *http.Request,
) {
	if identity(r).Role != "admin" {
		writeError(w, 403, "Administrator required")
		return
	}

	if a.offlineProvider == nil {
		writeError(w, 503, "Offline catalog unavailable")
		return
	}

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	var kind string
	if a.db.QueryRowContext(r.Context(), `
        SELECT l.type FROM libraries l
        JOIN books b ON b.library_id=l.id
        WHERE b.id=?
    `, book.ID).Scan(&kind) != nil || kind != "comics" {
		writeError(w, 400, "Comic library required")
		return
	}

	if _, ok := a.authorizeReaderArchive(w, book); !ok {
		return
	}

	evidence := a.analysisCatalog(r.Context(), book.ID)

	var exists bool
	if err := a.db.QueryRowContext(r.Context(), `
        SELECT EXISTS(
            SELECT 1 FROM collected_editions
            WHERE book_id=?
        )
    `, book.ID).Scan(&exists); err != nil {
		writeError(w, 503, "Collection status unavailable")
		return
	}

	writeJSON(w, 200, map[string]any{
		"catalog":  evidence,
		"modified": strconv.FormatInt(book.Modified, 10),
		"size":     book.Size,
		"existing": exists,
	})
}
