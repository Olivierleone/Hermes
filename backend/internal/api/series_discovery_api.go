package api

import (
	"log"
	"net/http"

	"hermes/internal/database"
)

// getSeriesIdentityCandidates returns possible catalog
// identities without modifying local metadata.
func (a *API) getSeriesIdentityCandidates(
	w http.ResponseWriter,
	r *http.Request,
) {
	result, err := database.DiscoverSeriesIdentityCandidates(
		a.db, r.PathValue("id"),
	)

	if err != nil {
		log.Printf("Discover series identities: %v", err)
		writeError(w, 500, "Unable to discover series identities")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, result)
}
