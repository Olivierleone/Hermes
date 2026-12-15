package api

import (
	"log"
	"net/http"

	"hermes/internal/archive"
	"hermes/internal/coverqueue"
)

// serveCoverStatus reports cached artwork availability and
// prioritizes missing covers through the persistent queue.
//
// Status responses must never be cached by the browser.
func (a *API) serveCoverStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if !archive.IsSupported(book.Format) {
		writeError(w, 501, "Cover format not supported yet")
		return
	}

	// Enforce library authorization before scheduling artwork.
	if err := coverqueue.AuthorizeBookCover(a.db, book); err != nil {
		log.Printf("Cover authorization failed: %v", err)
		writeError(w, 403, "Cover source unavailable or unauthorized")
		return
	}

	state, err := coverqueue.RequestVisibleCover(a.db, book)

	if err != nil {
		log.Printf("Cover status failed: %v", err)
		writeError(w, 500, "Unable to retrieve cover status")
		return
	}

	writeJSON(w, 200, state)
}
