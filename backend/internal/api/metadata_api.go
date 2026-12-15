package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"hermes/internal/database"
)

// metadataResponse separates extracted metadata from manual
// corrections so the editor can display and reset individual fields.
type metadataResponse struct {
	BookID    string                     `json:"bookId"`
	Title     string                     `json:"title"`
	Extracted *database.BookMetadata     `json:"extracted"`
	Overrides database.MetadataOverrides `json:"overrides"`
}

// getMetadata returns extracted metadata and persistent
// manual corrections for an available book.
func (a *API) getMetadata(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	response := metadataResponse{
		BookID: book.ID,
		Title:  book.Title,
		Overrides: database.MetadataOverrides{
			BookID: book.ID,
		},
	}

	extracted, err := database.GetBookMetadata(a.db, book.ID)

	if err == nil {
		response.Extracted = &extracted
	} else if !errors.Is(err, sql.ErrNoRows) {
		log.Printf("Get extracted metadata: %v", err)
		writeError(w, 500, "Unable to retrieve metadata")
		return
	}

	overrides, err := database.GetMetadataOverrides(a.db, book.ID)

	if err == nil {
		response.Overrides = overrides
	} else if !errors.Is(err, sql.ErrNoRows) {
		log.Printf("Get metadata overrides: %v", err)
		writeError(w, 500, "Unable to retrieve corrections")
		return
	}

	writeJSON(w, 200, response)
}

// saveMetadata validates and replaces manual corrections
// without modifying extracted metadata or source archives.
func (a *API) saveMetadata(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 128*1024)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input *database.MetadataOverrides

	if err := decoder.Decode(&input); err != nil || input == nil {
		writeError(w, 400, "Invalid metadata corrections")
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, 400, "Unexpected metadata content")
		return
	}

	if input.BookID != "" && input.BookID != book.ID {
		writeError(w, 400, "Book identity mismatch")
		return
	}

	input.BookID = book.ID

	if err := database.ValidateMetadataOverrides(*input); err != nil {
		writeError(w, 400, err.Error())
		return
	}

	if err := database.SaveMetadataOverrides(a.db, *input); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "Book not found")
			return
		}

		log.Printf("Save metadata corrections: %v", err)
		writeError(w, 500, "Unable to save metadata")
		return
	}

	a.getMetadata(w, r)
}

// resetMetadata removes manual corrections and restores
// automatically extracted metadata without affecting progress.
func (a *API) resetMetadata(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if err := database.ResetMetadataOverrides(a.db, book.ID); err != nil {
		log.Printf("Reset metadata: %v", err)
		writeError(w, 500, "Unable to reset metadata")
		return
	}

	a.getMetadata(w, r)
}
