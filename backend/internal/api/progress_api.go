package api

import (
	"encoding/json"
	"log"
	"net/http"

	"hermes/internal/database"
)

// getProgress returns stored progress for an available book, defaulting to page one when no record exists.
func (a *API) getProgress(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	progress, err := database.GetProgressForUser(userID(r), a.db, book.ID)

	if err != nil {
		log.Printf("Get progress: %v", err)
		writeError(w, 500, "Unable to retrieve progress")
		return
	}

	writeJSON(w, 200, progress)
}

// saveProgress handles PUT progress with a 4096-byte body limit and unknown-field rejection. Requires a known page count and valid one-based page; automatically completes the last page. Returns updated progress.
func (a *API) saveProgress(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	var input struct {
		CurrentPage int  `json:"currentPage"`
		Completed   bool `json:"completed"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		writeError(w, 400, "Invalid progress data")
		return
	}

	if input.CurrentPage < 1 {
		writeError(w, 400, "Invalid page number")
		return
	}

	if book.PageCount < 1 {
		writeError(w, 409, "Book page count unavailable")
		return
	}

	if input.CurrentPage > book.PageCount {
		writeError(w, 400, "Page exceeds book length")
		return
	}

	completed := input.Completed ||
		input.CurrentPage == book.PageCount

	if err := database.SaveProgressForUser(userID(r),
		a.db,
		book.ID,
		input.CurrentPage,
		completed,
	); err != nil {
		log.Printf("Save progress: %v", err)
		writeError(w, 500, "Unable to save progress")
		return
	}

	a.getProgress(w, r)
}

// completeBook marks an available book completed even when its page count is unknown, then returns its progress.
func (a *API) completeBook(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if err := database.MarkCompletedForUser(userID(r), a.db, book.ID); err != nil {
		log.Printf("Complete book: %v", err)
		writeError(w, 500, "Unable to complete book")
		return
	}

	a.getProgress(w, r)
}

// resetProgress deletes saved progress for an available book and returns the default progress representation.
func (a *API) resetProgress(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if err := database.ResetProgressForUser(userID(r), a.db, book.ID); err != nil {
		log.Printf("Reset progress: %v", err)
		writeError(w, 500, "Unable to reset progress")
		return
	}

	a.getProgress(w, r)
}
