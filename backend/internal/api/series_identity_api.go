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

// getSeriesIdentity returns the confirmed series identity.
func (a *API) getSeriesIdentity(
	w http.ResponseWriter,
	r *http.Request,
) {
	result, err := database.GetSeriesIdentityOverride(
		a.db, r.PathValue("id"),
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "No confirmed series identity")
		return
	}

	if err != nil {
		log.Printf("Get series identity: %v", err)
		writeError(w, 500, "Unable to retrieve identity")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, result)
}

// setSeriesIdentity validates and persists a confirmed
// identity without modifying source archives.
func (a *API) setSeriesIdentity(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 16384)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input *database.SeriesIdentityOverride

	if err := decoder.Decode(&input); err != nil || input == nil {
		writeError(w, 400, "Invalid series identity")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, 400, "Unexpected JSON content")
		return
	}

	id := r.PathValue("id")

	if input.SeriesID != "" && input.SeriesID != id {
		writeError(w, 400, "Series identity mismatch")
		return
	}

	input.SeriesID = id

	if err := database.ValidateSeriesIdentityOverride(*input); err != nil {
		writeError(w, 400, err.Error())
		return
	}

	err := database.SaveSeriesIdentityOverride(a.db, *input)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Series not found")
		return
	}

	if err != nil {
		log.Printf("Save series identity: %v", err)
		writeError(w, 500, "Unable to save identity")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

// resetSeriesIdentity removes a confirmed series identity
// and restores inherited metadata.
func (a *API) resetSeriesIdentity(
	w http.ResponseWriter,
	r *http.Request,
) {
	err := database.ResetSeriesIdentityOverride(
		a.db, r.PathValue("id"),
	)

	if err != nil {
		log.Printf("Reset series identity: %v", err)
		writeError(w, 500, "Unable to reset identity")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
