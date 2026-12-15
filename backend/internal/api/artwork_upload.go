package api

import (
	"bytes"
	"errors"
	"log"
	"net/http"

	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/thumbnail"
)

// uploadArtwork validates and stores replacement artwork
// without trusting client filenames or modifying source archives.
func (a *API) uploadArtwork(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if _, err := librarysecurity.AuthorizeArchive(
		a.db, book,
	); err != nil {
		writeError(w, 403, "Artwork source unauthorized")
		return
	}

	if r.ContentLength > int64(thumbnail.MaxSourceBytes) {
		writeError(w, 413, "Artwork exceeds upload size limit")
		return
	}

	r.Body = http.MaxBytesReader(
		w, r.Body, int64(thumbnail.MaxSourceBytes),
	)

	defer r.Body.Close()

	if !acquireArtworkSlot(r) {
		return
	}

	defer func() { <-artworkSourceSlots }()

	release := thumbnail.CoverLocks.Acquire(
		"manual-artwork:" + book.ID,
	)
	defer release()

	if r.Context().Err() != nil {
		return
	}

	originalKey, source, err :=
		thumbnail.StoreUploadedArtwork(r.Body)

	if err != nil {
		var sizeErr *http.MaxBytesError

		if errors.As(err, &sizeErr) {
			writeError(w, 413, "Artwork exceeds upload size limit")
			return
		}

		log.Printf("Upload artwork: %v", err)
		writeError(w, 422, "Unable to accept uploaded image")
		return
	}

	crop, err := thumbnail.SuggestCrop(
		source.Width,
		source.Height,
		thumbnail.CropSmart,
	)

	if err != nil {
		writeError(w, 422, "Invalid artwork dimensions")
		return
	}

	if r.Context().Err() != nil {
		return
	}

	artworkKey, err := thumbnail.StoreCustomArtwork(
		bytes.NewReader(source.Data),
		crop,
	)

	if err != nil {
		log.Printf("Generate uploaded artwork: %v", err)
		writeError(w, 500, "Unable to generate artwork")
		return
	}

	// Recheck authorization before publishing the override.
	if _, err := librarysecurity.AuthorizeArchive(
		a.db, book,
	); err != nil {
		writeError(w, 409, "Book source changed")
		return
	}

	if r.Context().Err() != nil {
		return
	}

	artwork := database.BookArtwork{
		BookID:      book.ID,
		Source:      "upload",
		CropMode:    "smart",
		X:           crop.X,
		Y:           crop.Y,
		Width:       crop.Width,
		Height:      crop.Height,
		SourcePage:  1,
		ArtworkKey:  artworkKey,
		OriginalKey: originalKey,
	}

	if err := database.SaveBookArtwork(
		a.db, artwork,
	); err != nil {
		log.Printf("Save uploaded artwork: %v", err)
		writeError(w, 500, "Unable to save artwork")
		return
	}

	a.getArtwork(w, r)
}
