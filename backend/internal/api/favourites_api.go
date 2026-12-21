package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"hermes/internal/database"
)

// listFavourites returns the authenticated account's saved book IDs.
func (a *API) listFavourites(w http.ResponseWriter, r *http.Request) {
	ids, err := database.ListFavouriteIDs(a.db, userID(r))

	if err != nil {
		log.Printf("List favourites: %v", err)
		writeError(w, 500, "Unable to retrieve favourites")
		return
	}

	writeJSON(w, 200, map[string]any{
		"bookIds": ids,
	})
}

// saveFavourite changes a favourite for the authenticated account.
func (a *API) saveFavourite(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Favourite *bool `json:"favourite"`
	}

	if !decodeAuth(w, r, &input) {
		return
	}

	if input.Favourite == nil {
		writeError(w, 400, "Favourite status required")
		return
	}

	bookID := r.PathValue("id")

	if *input.Favourite {
		book, ok := a.findBook(w, r, bookID)
		if !ok {
			return
		}
		bookID = book.ID
	}

	err := database.SetFavourite(
		a.db,
		userID(r),
		bookID,
		*input.Favourite,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Book unavailable")
		return
	}

	if err != nil {
		log.Printf("Save favourite: %v", err)
		writeError(w, 500, "Unable to save favourite")
		return
	}

	writeJSON(w, 200, map[string]any{
		"bookId":    bookID,
		"favourite": *input.Favourite,
	})
}
