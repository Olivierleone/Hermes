package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"hermes/internal/database"
)

// getChronologyLocation returns current original issue
// location evidence without opening archive image streams.
func (a *API) getChronologyLocation(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	id := r.PathValue("id")

	if id == "" || len(id) > 200 {
		writeError(w, 400, "Invalid chronology placement")
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(), 3*time.Second,
	)

	defer cancel()

	result, err := database.GetChronologyIssueLocation(
		ctx, a.db, id,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Chronology placement not found")
		return
	}

	if err != nil {
		if r.Context().Err() != nil {
			return
		}

		if errors.Is(err, context.DeadlineExceeded) {
			writeError(w, 503, "Issue location lookup timed out")
			return
		}

		log.Printf("Chronology issue location: %v", err)

		writeError(
			w, 500, "Unable to retrieve issue location",
		)

		return
	}

	writeJSON(w, 200, result)
}
