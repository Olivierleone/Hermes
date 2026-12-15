package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/thumbnail"
)

// artworkInput describes a manual crop operation.
type artworkInput struct {
	Source     string                  `json:"source"`
	Mode       string                  `json:"mode"`
	SourcePage int                     `json:"sourcePage"`
	Crop       thumbnail.CropRectangle `json:"crop"`
}

// acquireArtworkSlot reserves bounded manual artwork
// processing capacity until the request finishes.
func acquireArtworkSlot(r *http.Request) bool {
	select {
	case artworkSourceSlots <- struct{}{}:
		return true
	case <-r.Context().Done():
		return false
	}
}

// getArtwork returns persistent artwork preferences.
func (a *API) getArtwork(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	artwork, err := database.GetBookArtwork(a.db, book.ID)

	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 200, nil)
		return
	}

	if err != nil {
		log.Printf("Get artwork: %v", err)
		writeError(w, 500, "Unable to retrieve artwork")
		return
	}

	writeJSON(w, 200, artwork)
}

// saveArtwork generates and publishes a manually selected
// crop using the original full-resolution archive image.
func (a *API) saveArtwork(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input *artworkInput

	if err := decoder.Decode(&input); err != nil || input == nil {
		writeError(w, 400, "Invalid artwork settings")
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, 400, "Unexpected artwork content")
		return
	}

	if input.SourcePage < 1 {
		writeError(w, 400, "Invalid source page")
		return
	}

	switch input.Mode {
	case "original", "smart", "left", "right", "center":
	case "custom":
		if err := input.Crop.Validate(); err != nil {
			writeError(w, 400, err.Error())
			return
		}
	default:
		writeError(w, 400, "Invalid crop mode")
		return
	}

	if !acquireArtworkSlot(r) {
		return
	}

	defer func() { <-artworkSourceSlots }()

	release := thumbnail.CoverLocks.Acquire(
		"manual-artwork:" + book.ID,
	)
	defer release()

	var source thumbnail.ArtworkSource
	var err error

	sourceType := "archive"
	originalKey := ""

	switch input.Source {
	case "", "archive":
		source, err = a.loadArchiveArtwork(
			book, input.SourcePage,
		)

	case "upload":
		if _, authErr := librarysecurity.AuthorizeArchive(
			a.db, book,
		); authErr != nil {
			writeError(w, 403, "Artwork source unauthorized")
			return
		}

		existing, lookupErr := database.GetBookArtwork(
			a.db, book.ID,
		)

		if lookupErr != nil || existing.Source != "upload" {
			writeError(w, 404, "Uploaded artwork unavailable")
			return
		}

		sourceType = "upload"
		originalKey = existing.OriginalKey
		input.SourcePage = 1

		source, err = thumbnail.LoadUploadedArtwork(
			originalKey,
		)

	default:
		writeError(w, 400, "Invalid artwork source")
		return
	}

	if err != nil {
		log.Printf("Load artwork source: %v", err)
		writeError(w, 422, "Unable to read original artwork")
		return
	}

	crop := input.Crop

	if input.Mode != "custom" {
		crop, err = thumbnail.SuggestCrop(
			source.Width,
			source.Height,
			thumbnail.CropMode(input.Mode),
		)

		if err != nil {
			writeError(w, 400, err.Error())
			return
		}
	}

	if r.Context().Err() != nil {
		return
	}

	key, err := thumbnail.StoreCustomArtwork(
		bytes.NewReader(source.Data),
		crop,
	)

	if err != nil {
		log.Printf("Generate custom artwork: %v", err)
		writeError(w, 500, "Unable to generate artwork")
		return
	}

	// Recheck the archive before publishing the override.
	authorized, err := librarysecurity.AuthorizeArchive(
		a.db, book,
	)

	if err != nil {
		writeError(w, 409, "Artwork source changed")
		return
	}

	if err := librarysecurity.ValidateArchiveSource(
		authorized.Path, book.Modified, book.Size,
	); err != nil {
		writeError(w, 409, "Artwork source changed")
		return
	}

	if r.Context().Err() != nil {
		return
	}

	artwork := database.BookArtwork{
		BookID:      book.ID,
		Source:      sourceType,
		OriginalKey: originalKey,
		CropMode:    input.Mode,
		X:           crop.X,
		Y:           crop.Y,
		Width:       crop.Width,
		Height:      crop.Height,
		SourcePage:  input.SourcePage,
		ArtworkKey:  key,
	}

	if err := database.SaveBookArtwork(a.db, artwork); err != nil {
		log.Printf("Save artwork: %v", err)
		writeError(w, 500, "Unable to save artwork")
		return
	}

	a.getArtwork(w, r)
}

// resetArtwork removes manual customization and restores
// normal automatic cover selection.
func (a *API) resetArtwork(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	release := thumbnail.CoverLocks.Acquire(
		"manual-artwork:" + book.ID,
	)
	defer release()

	if err := database.ResetBookArtwork(a.db, book.ID); err != nil {
		log.Printf("Reset artwork: %v", err)
		writeError(w, 500, "Unable to reset artwork")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, nil)
}
