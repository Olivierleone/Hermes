package api

import (
	"database/sql"
	"errors"
	"net/http"

	"hermes/internal/database"
)

// universeManagementFailure maps management failures to
// public responses without exposing internal SQL errors.
func universeManagementFailure(
	w http.ResponseWriter,
	operation string,
	err error,
) {
	switch {
	case errors.Is(err, database.ErrInvalidUniverseInput):
		writeError(w, 400, "Invalid universe input")

	case errors.Is(err, database.ErrUniverseNameConflict):
		writeError(w, 409, "Universe name already exists")

	case errors.Is(err, sql.ErrNoRows):
		writeError(w, 404, "Book or universe not found")

	default:
		universeFailure(w, operation, err)
	}
}

// createUniverse creates a user-defined franchise collection.
func (a *API) createUniverse(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeTimelineInput[database.UniverseInput](w, r)
	if !ok {
		return
	}

	result, err := database.CreateCustomUniverse(a.db, *input)
	if err != nil {
		universeManagementFailure(w, "create", err)
		return
	}

	writeJSON(w, 201, result)
}

// getBookUniverses returns current membership and provenance.
func (a *API) getBookUniverses(
	w http.ResponseWriter,
	r *http.Request,
) {
	result, err := database.GetBookUniverseAssignments(
		a.db, r.PathValue("id"),
	)

	if err != nil {
		universeManagementFailure(w, "get assignments", err)
		return
	}

	writeJSON(w, 200, result)
}

// setBookUniverses replaces a book's explicit universe memberships.
func (a *API) setBookUniverses(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeTimelineInput[database.UniverseMembershipInput](w, r)

	if !ok {
		return
	}

	err := database.SetBookUniverseAssignments(
		a.db, r.PathValue("id"), *input,
	)

	if err != nil {
		universeManagementFailure(w, "set assignments", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// resetBookUniverses restores automatic franchise classification.
func (a *API) resetBookUniverses(
	w http.ResponseWriter,
	r *http.Request,
) {
	err := database.ResetBookUniverseAssignments(
		a.db, r.PathValue("id"),
	)

	if err != nil {
		universeManagementFailure(w, "reset assignments", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
