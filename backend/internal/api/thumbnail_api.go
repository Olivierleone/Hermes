package api

import (
	"log"
	"net/http"
	"time"

	"hermes/internal/archive"
	"hermes/internal/coverqueue"
	"hermes/internal/thumbnail"
)

// serveThumbnail delivers existing cached JPEG artwork.
//
// Missing covers return a non-cacheable response so the
// frontend can request prioritized background generation.
//
// Image requests never decode source archives or wait
// for active cover generation.
func (a *API) serveThumbnail(
	w http.ResponseWriter,
	r *http.Request,
) {
	start := time.Now()

	// Prevent browsers from caching temporary error responses.
	w.Header().Set("Cache-Control", "no-store")

	book, ok := a.findBook(w, r.PathValue("id"))
	if !ok {
		return
	}

	if !archive.IsSupported(book.Format) {
		writeError(w, 501, "Cover format not supported yet")
		return
	}

	// Apply the same authorization rules as the cover queue.
	if err := coverqueue.AuthorizeBookCover(a.db, book); err != nil {
		writeError(w, 403, "Cover source unavailable or unauthorized")
		return
	}

	destination := thumbnail.CoverPath(
		book.ID,
		book.Modified,
		book.Size,
	)

	// Missing artwork is handled by the cover status endpoint.
	if !thumbnail.CoverExists(destination) {
		w.Header().Set("X-Hermes-Cache", "MISS")
		writeError(w, 404, "Cover not generated yet")
		return
	}

	// Only successfully generated artwork receives cache headers.
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Hermes-Cache", "HIT")

	http.ServeFile(w, r, destination)

	log.Printf("Cover %.8s | HIT | %s",
		book.ID, time.Since(start))
}
