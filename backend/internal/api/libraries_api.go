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

// libraryInput describes the configuration supplied when
// creating or updating a registered library.
type libraryInput struct {
	Name     string `json:"name"`
	RootPath string `json:"rootPath"`
	Type     string `json:"type"`
}

// decodeLibraryInput reads and validates the structure of a
// library configuration request with a bounded request body.
func decodeLibraryInput(
	w http.ResponseWriter,
	r *http.Request,
) (libraryInput, bool) {
	var input libraryInput

	r.Body = http.MaxBytesReader(w, r.Body, 16384)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		writeError(w, 400, "Invalid library configuration")
		return input, false
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, 400, "Unexpected JSON content")
		return input, false
	}

	return input, true
}

// listLibraries returns all registered libraries with their
// configuration and available book counts.
func (a *API) listLibraries(
	w http.ResponseWriter,
	r *http.Request,
) {
	libraries, err := database.ListLibraries(a.db)
	if err != nil {
		log.Printf("List libraries: %v", err)
		writeError(w, 500, "Unable to retrieve libraries")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	if identity(r).Role == "reader" {
		for i := range libraries {
			libraries[i].RootPath = ""
		}
	}
	writeJSON(w, 200, libraries)
}

// getLibrary returns a registered library by its stable ID.
func (a *API) getLibrary(
	w http.ResponseWriter,
	r *http.Request,
) {
	library, err := database.GetLibrary(
		a.db, r.PathValue("id"),
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Library not found")
		return
	}

	if err != nil {
		log.Printf("Get library: %v", err)
		writeError(w, 500, "Unable to retrieve library")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	if identity(r).Role == "reader" {
		library.RootPath = ""
	}
	writeJSON(w, 200, library)
}

// createLibrary registers a new independent collection.
// Archive discovery is performed separately by the scan endpoint.
func (a *API) createLibrary(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeLibraryInput(w, r)
	if !ok {
		return
	}

	root, err := validateAllowedRoot(input.RootPath)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}

	input.RootPath = root

	library, err := database.CreateLibrary(
		a.db,
		input.Name,
		input.RootPath,
		input.Type,
	)

	if err != nil {
		log.Printf("Create library: %v", err)
		writeError(w, 400, err.Error())
		return
	}

	writeJSON(w, 201, library)
}

// configureLibrary updates library settings while preserving
// its stable identity and existing book ownership.
func (a *API) configureLibrary(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeLibraryInput(w, r)
	if !ok {
		return
	}

	root, err := validateAllowedRoot(input.RootPath)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}

	input.RootPath = root

	library, err := database.ConfigureLibrary(
		a.db,
		r.PathValue("id"),
		input.Name,
		input.RootPath,
		input.Type,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Library not found")
		return
	}

	if err != nil {
		log.Printf("Configure library: %v", err)
		writeError(w, 400, err.Error())
		return
	}

	writeJSON(w, 200, library)
}

// scanLibrary discovers files in the registered root and
// synchronizes only the selected library.
//
// Returns synchronization counts and elapsed timings.
// Source archive files are never modified by scanning.
func (a *API) scanLibrary(
	w http.ResponseWriter,
	r *http.Request,
) {
	library, err := database.GetLibrary(a.db, r.PathValue("id"))

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Library not found")
		return
	}

	if err != nil {
		log.Printf("Library lookup: %v", err)
		writeError(w, 500, "Unable to retrieve library")
		return
	}

	if _, err := validateAllowedRoot(library.RootPath); err != nil {
		writeError(w, 403, "Library root is not permitted")
		return
	}

	result, err := database.ScanRegisteredLibrary(
		a.db, r.PathValue("id"),
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Library not found")
		return
	}

	if err != nil {
		log.Printf("Scan library: %v", err)
		writeError(w, 400, err.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	// Schedule missing covers without delaying the scan response.
	if a.coverDispatcher != nil {
		a.coverDispatcher.Request(r.PathValue("id"))
	}

	writeJSON(w, 200, result)
}
