package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/thumbnail"
)

type showcaseArtworkInput struct {
	Source         string                  `json:"source"`
	SourceModified string                  `json:"sourceModified"`
	SourceSize     *int64                  `json:"sourceSize"`
	SourcePage     int                     `json:"sourcePage"`
	Crop           thumbnail.CropRectangle `json:"crop"`
}

func validateShowcaseFingerprint(
	w http.ResponseWriter,
	book database.BookRecord,
	modified string,
	size *int64,
) bool {
	if modified == "" || size == nil || *size < 0 {
		writeError(w, 400, "Archive fingerprint required")
		return false
	}

	parsed, err := strconv.ParseInt(modified, 10, 64)

	if err != nil {
		writeError(w, 400, "Invalid archive fingerprint")
		return false
	}

	if parsed != book.Modified || *size != book.Size {
		writeError(w, 409, "Archive changed; reopen artwork editor")
		return false
	}

	return true
}

func validateShowcaseQueryFingerprint(
	w http.ResponseWriter,
	r *http.Request,
	book database.BookRecord,
) bool {
	query := r.URL.Query()

	size, err := strconv.ParseInt(
		query.Get("sourceSize"), 10, 64,
	)

	if err != nil {
		writeError(w, 400, "Invalid archive fingerprint")
		return false
	}

	return validateShowcaseFingerprint(
		w, book, query.Get("sourceModified"), &size,
	)
}

func showcaseSurface(w http.ResponseWriter, r *http.Request) (string, bool) {
	surface := r.PathValue("surface")

	switch surface {
	case "front", "spine", "back":
		return surface, true
	default:
		writeError(w, 400, "Invalid showcase surface")
		return "", false
	}
}

func showcaseAdmin(w http.ResponseWriter, r *http.Request) bool {
	if identity(r).Role != "admin" {
		writeError(w, 403, "Administrator required")
		return false
	}

	return true
}

func (a *API) getShowcaseArtwork(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if _, err := librarysecurity.AuthorizeArchive(a.db, book); err != nil {
		writeError(w, 403, "Book source unauthorized")
		return
	}

	items, err := database.ListShowcaseArtwork(a.db, book.ID)
	if err != nil {
		log.Printf("List showcase artwork: %v", err)
		writeError(w, 500, "Unable to retrieve showcase artwork")
		return
	}

	writeJSON(w, 200, items)
}

func (a *API) serveShowcaseArtwork(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	surface, ok := showcaseSurface(w, r)
	if !ok {
		return
	}

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	authorized, err := librarysecurity.AuthorizeArchive(a.db, book)
	if err != nil {
		writeError(w, 403, "Book source unauthorized")
		return
	}

	items, err := database.ListShowcaseArtwork(a.db, book.ID)
	if err != nil {
		writeError(w, 500, "Unable to retrieve showcase artwork")
		return
	}

	for _, item := range items {
		if item.Surface != surface {
			continue
		}

		if item.Source == "archive" {
			if librarysecurity.ValidateArchiveSource(
				authorized.Path, book.Modified, book.Size,
			) != nil {
				writeError(w, 409, "Archive source changed")
				return
			}
		}

		path, err := thumbnail.ShowcaseArtworkPath(item.ArtworkKey)
		if err != nil {
			writeError(w, 500, "Invalid stored artwork")
			return
		}

		file, err := os.Open(path)
		if err != nil {
			writeError(w, 404, "Surface image unavailable")
			return
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			writeError(w, 404, "Surface image unavailable")
			return
		}

		w.Header().Set("Content-Type", "image/jpeg")
		http.ServeContent(w, r, "surface.jpg", time.Time{}, file)
		return
	}

	writeError(w, 404, "No assigned surface artwork")
}

func (a *API) publishShowcaseArtwork(
	w http.ResponseWriter,
	r *http.Request,
	book database.BookRecord,
	surface string,
	sourceType string,
	sourcePage int,
	originalKey string,
	source thumbnail.ArtworkSource,
	crop thumbnail.CropRectangle,
) {
	if r.Context().Err() != nil {
		return
	}

	key, err := thumbnail.StoreShowcaseArtwork(
		bytes.NewReader(source.Data),
		crop,
	)

	if err != nil {
		log.Printf("Generate showcase artwork: %v", err)
		writeError(w, 422, "Unable to generate surface artwork")
		return
	}

	authorized, err := librarysecurity.AuthorizeArchive(a.db, book)
	if err != nil || librarysecurity.ValidateArchiveSource(
		authorized.Path, book.Modified, book.Size,
	) != nil {
		writeError(w, 409, "Book source changed")
		return
	}

	if r.Context().Err() != nil {
		return
	}

	item := database.ShowcaseArtwork{
		BookID:         book.ID,
		Surface:        surface,
		Source:         sourceType,
		SourcePage:     sourcePage,
		X:              crop.X,
		Y:              crop.Y,
		Width:          crop.Width,
		Height:         crop.Height,
		ArtworkKey:     key,
		OriginalKey:    originalKey,
		SourceModified: book.Modified,
		SourceSize:     book.Size,
	}

	if err := database.SaveShowcaseArtwork(a.db, item); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 409, "Book source changed")
			return
		}

		log.Printf("Save showcase artwork: %v", err)
		writeError(w, 500, "Unable to save surface artwork")
		return
	}

	a.getShowcaseArtwork(w, r)
}

func (a *API) saveShowcaseArtwork(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input *showcaseArtworkInput

	if err := decoder.Decode(&input); err != nil || input == nil {
		writeError(w, 400, "Invalid showcase settings")
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, 400, "Unexpected showcase content")
		return
	}

	if input.Source == "" {
		input.Source = "archive"
	}

	if input.Source != "archive" && input.Source != "upload" {
		writeError(w, 400, "Invalid artwork source")
		return
	}

	if input.Source == "upload" && input.SourcePage != 1 {
		writeError(w, 400, "Invalid uploaded source page")
		return
	}

	if input.SourcePage < 1 {
		writeError(w, 400, "Invalid source page")
		return
	}

	if err := input.Crop.Validate(); err != nil {
		writeError(w, 400, "Invalid surface crop")
		return
	}

	if !acquireArtworkSlot(r) {
		return
	}
	defer func() { <-artworkSourceSlots }()

	release := thumbnail.CoverLocks.Acquire(
		"showcase-artwork:" + book.ID,
	)
	defer release()

	if r.Context().Err() != nil {
		return
	}

	if !validateShowcaseFingerprint(
		w, book, input.SourceModified, input.SourceSize,
	) {
		return
	}

	if input.Source == "upload" {
		authorized, err := librarysecurity.AuthorizeArchive(a.db, book)

		if err != nil || librarysecurity.ValidateArchiveSource(
			authorized.Path, book.Modified, book.Size,
		) != nil {
			writeError(w, 409, "Book source changed")
			return
		}

		items, err := database.ListShowcaseArtwork(a.db, book.ID)

		if err != nil {
			writeError(w, 500, "Unable to retrieve uploaded artwork")
			return
		}

		for _, item := range items {
			if item.Surface != surface ||
				item.Source != "upload" ||
				item.OriginalKey == "" {
				continue
			}

			source, err := thumbnail.LoadUploadedArtwork(item.OriginalKey)

			if err != nil {
				log.Printf("Load original showcase upload: %v", err)
				writeError(w, 422, "Original uploaded artwork unavailable")
				return
			}

			a.publishShowcaseArtwork(
				w, r, book, surface, "upload",
				1, item.OriginalKey, source, input.Crop,
			)

			return
		}

		writeError(w, 404, "No uploaded artwork for this surface")
		return
	}

	source, err := a.loadArchiveArtwork(book, input.SourcePage)
	if err != nil {
		log.Printf("Load showcase source: %v", err)
		writeError(w, 422, "Unable to read archive artwork")
		return
	}

	a.publishShowcaseArtwork(
		w, r, book, surface, "archive",
		input.SourcePage, "", source, input.Crop,
	)
}

func (a *API) uploadShowcaseArtwork(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	if _, err := librarysecurity.AuthorizeArchive(a.db, book); err != nil {
		writeError(w, 403, "Book source unauthorized")
		return
	}

	if !validateShowcaseQueryFingerprint(w, r, book) {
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
		"showcase-artwork:" + book.ID,
	)
	defer release()

	if r.Context().Err() != nil {
		return
	}

	originalKey, source, err := thumbnail.StoreUploadedArtwork(r.Body)

	if err != nil {
		var sizeErr *http.MaxBytesError

		if errors.As(err, &sizeErr) {
			writeError(w, 413, "Artwork exceeds upload size limit")
			return
		}

		log.Printf("Upload showcase artwork: %v", err)
		writeError(w, 422, "Unable to accept uploaded image")
		return
	}

	crop := thumbnail.CropRectangle{
		Width:  1,
		Height: 1,
	}

	a.publishShowcaseArtwork(
		w, r, book, surface, "upload",
		1, originalKey, source, crop,
	)
}

func (a *API) resetShowcaseArtwork(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	if _, err := librarysecurity.AuthorizeArchive(a.db, book); err != nil {
		writeError(w, 403, "Book source unauthorized")
		return
	}

	release := thumbnail.CoverLocks.Acquire(
		"showcase-artwork:" + book.ID,
	)
	defer release()

	if r.Context().Err() != nil {
		return
	}

	if !validateShowcaseQueryFingerprint(w, r, book) {
		return
	}

	authorized, err := librarysecurity.AuthorizeArchive(a.db, book)
	if err != nil || librarysecurity.ValidateArchiveSource(
		authorized.Path, book.Modified, book.Size,
	) != nil {
		writeError(w, 409, "Archive source changed")
		return
	}

	if err := database.ResetShowcaseArtworkVerified(
		a.db, book.ID, surface, book.Modified, book.Size,
	); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, 409, "Archive source changed")
			return
		}
		log.Printf("Reset showcase artwork: %v", err)
		writeError(w, 500, "Unable to reset surface artwork")
		return
	}

	a.getShowcaseArtwork(w, r)
}
