package api

import (
	"log"
	"net/http"
	"strconv"

	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/thumbnail"
)

func (a *API) previewShowcaseUpload(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if !showcaseAdmin(w, r) {
		return
	}

	surface, ok := showcaseSurface(w, r)
	if !ok {
		return
	}

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if !validateShowcaseQueryFingerprint(w, r, book) {
		return
	}

	authorized, err := librarysecurity.AuthorizeArchive(a.db, book)

	if err != nil {
		writeError(w, 403, "Artwork source unauthorized")
		return
	}

	if librarysecurity.ValidateArchiveSource(
		authorized.Path, book.Modified, book.Size,
	) != nil {
		writeError(w, 409, "Archive source changed")
		return
	}

	if !acquireArtworkSlot(r) {
		return
	}

	defer func() { <-artworkSourceSlots }()

	items, err := database.ListShowcaseArtwork(a.db, book.ID)

	if err != nil {
		writeError(w, 500, "Unable to retrieve artwork")
		return
	}

	for _, item := range items {
		if item.Surface != surface ||
			item.Source != "upload" ||
			item.OriginalKey == "" {
			continue
		}

		source, err := thumbnail.LoadUploadedArtwork(
			item.OriginalKey,
		)

		if err != nil {
			log.Printf("Preview showcase upload: %v", err)
			writeError(w, 422, "Original artwork unavailable")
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

		current, err := librarysecurity.AuthorizeArchive(a.db, book)

		if err != nil ||
			current.Path != authorized.Path ||
			current.LibraryID != authorized.LibraryID ||
			librarysecurity.ValidateArchiveSource(
				current.Path, book.Modified, book.Size,
			) != nil {
			writeError(w, 409, "Archive source changed")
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
		return
	}

	writeError(w, 404, "No uploaded artwork for this surface")
}
