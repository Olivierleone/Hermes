package api

import (
	"log"
	"net/http"
	"strconv"

	"hermes/internal/database"
)

// continueReading handles GET /api/continue-reading; accepts a limit query parameter and returns incomplete reading history with no-store caching, or HTTP 500.
func (a *API) continueReading(
	w http.ResponseWriter,
	r *http.Request,
) {
	limit, _ := strconv.Atoi(
		r.URL.Query().Get("limit"),
	)

	books, err := database.ContinueReadingForUser(userID(r),
		a.db,
		limit,
	)

	if err != nil {
		log.Printf("Continue reading: %v", err)
		writeError(w, 500, "Unable to retrieve reading history")
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	writeJSON(w, 200, books)
}
