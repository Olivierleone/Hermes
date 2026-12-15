package api

import (
	"log"
	"net/http"
	"strconv"

	"hermes/internal/database"
)

// recentlyAdded returns recently imported available books using the optional limit query parameter. Disables response caching and reports database failures.
func (a *API) recentlyAdded(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	books, err := database.RecentlyAddedForUser(userID(r), a.db, limit)

	if err != nil {
		log.Printf("Recently added: %v", err)
		writeError(w, 500, "Unable to retrieve recently added books")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, books)
}
