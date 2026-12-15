package api

import (
	"log"
	"net/http"
	"strconv"

	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/thumbnail"
)

// previewArtwork serves bounded original artwork for the
// manual crop editor without modifying the source archive.
func (a *API) previewArtwork(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if !archive.IsSupported(book.Format) {
		writeError(w, 501, "Artwork format not supported")
		return
	}

	page := 1

	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)

		if err != nil || parsed < 1 {
			writeError(w, 400, "Invalid source page")
			return
		}

		page = parsed
	}

	if !acquireArtworkSlot(r) {
		return
	}

	defer func() { <-artworkSourceSlots }()

	var source thumbnail.ArtworkSource
	var err error

	switch r.URL.Query().Get("source") {
	case "", "archive":
		source, err = a.loadArchiveArtwork(book, page)

	case "upload":
		if _, authErr := librarysecurity.AuthorizeArchive(
			a.db, book,
		); authErr != nil {
			writeError(w, 403, "Artwork source unauthorized")
			return
		}

		artwork, lookupErr := database.GetBookArtwork(
			a.db, book.ID,
		)

		if lookupErr != nil || artwork.Source != "upload" {
			writeError(w, 404, "Uploaded artwork unavailable")
			return
		}

		source, err = thumbnail.LoadUploadedArtwork(
			artwork.OriginalKey,
		)

	default:
		writeError(w, 400, "Invalid artwork source")
		return
	}

	if err != nil {
		log.Printf("Preview artwork: %v", err)
		writeError(w, 422, "Unable to preview artwork")
		return
	}

	var contentType string

	switch source.Format {
	case "jpeg":
		contentType = "image/jpeg"
	case "png":
		contentType = "image/png"
	case "gif":
		contentType = "image/gif"
	case "webp":
		contentType = "image/webp"
	case "bmp":
		contentType = "image/bmp"
	default:
		writeError(w, 415, "Unsupported preview image")
		return
	}

	if r.Context().Err() != nil {
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(source.Data)))
	w.Header().Set("X-Artwork-Width", strconv.Itoa(source.Width))
	w.Header().Set("X-Artwork-Height", strconv.Itoa(source.Height))

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(source.Data)
}
