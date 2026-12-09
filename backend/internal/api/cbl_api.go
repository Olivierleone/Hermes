package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"hermes/internal/database"
	"hermes/internal/readinglist"
)

// importCBL imports a bounded static reading-list document.
//
// Universe assignment is explicit. The imported reading order
// is not represented as verified fictional chronology.
func (a *API) importCBL(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(
		w, r.Body, readinglist.MaxCBLBytes,
	)

	list, err := readinglist.ParseCBL(r.Body)

	if err != nil {
		var tooLarge *http.MaxBytesError

		if errors.As(err, &tooLarge) {
			writeError(w, 413, "CBL file too large")
		} else {
			writeError(w, 400, "Invalid CBL reading list")
		}

		return
	}

	input := database.CBLImportInput{
		Name:        list.Name,
		Description: list.Description,
		UniverseID:  r.URL.Query().Get("universeId"),
		Entries: make(
			[]database.CBLImportEntry,
			0, len(list.Entries),
		),
	}

	for _, entry := range list.Entries {
		external, err := encodeCBLReferences(entry.Databases)

		if err != nil {
			writeError(w, 400, "Invalid CBL references")
			return
		}

		input.Entries = append(
			input.Entries,
			database.CBLImportEntry{
				Comic:              entry.Comic,
				ExternalReferences: external,
				RawVolume:          entry.RawVolume,
				RawYear:            entry.RawYear,
			},
		)
	}

	result, err := database.ImportCBLReadingList(a.db, input)

	if errors.Is(err, database.ErrInvalidCBLImport) {
		writeError(w, 400, "Invalid CBL import")
		return
	}

	if err != nil {
		timelineFailure(w, "CBL import", err)
		return
	}

	status := http.StatusCreated

	if result.AlreadyImported {
		status = http.StatusOK
	}

	w.Header().Set(
		"Location",
		"/api/timelines/"+result.TimelineID,
	)

	writeJSON(w, status, result)
}

// encodeCBLReferences preserves external comic identifiers
// without attempting unverified external ID matching.
func encodeCBLReferences(
	references []readinglist.CBLDatabaseReference,
) (json.RawMessage, error) {
	return json.Marshal(references)
}
