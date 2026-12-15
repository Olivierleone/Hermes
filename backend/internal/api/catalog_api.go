package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"unicode/utf8"

	"hermes/internal/database"
)

// catalogPagination validates bounded catalog requests.
func catalogPagination(
	w http.ResponseWriter,
	r *http.Request,
	fallback int,
) (int, int, bool) {
	limit, offset := fallback, 0

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)

		if err != nil || parsed < 1 || parsed > 200 {
			writeError(w, 400, "Invalid catalog limit")
			return 0, 0, false
		}

		limit = parsed
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)

		if err != nil || parsed < 0 {
			writeError(w, 400, "Invalid catalog offset")
			return 0, 0, false
		}

		offset = parsed
	}

	return limit, offset, true
}

// listCuratedOrders retrieves locally relevant source lists.
func (a *API) listCuratedOrders(
	w http.ResponseWriter,
	r *http.Request,
) {
	limit, offset, ok := catalogPagination(w, r, 24)

	if !ok {
		return
	}

	search := r.URL.Query().Get("search")

	if !utf8.ValidString(search) ||
		utf8.RuneCountInString(search) > 500 {
		writeError(w, 400, "Invalid catalog search")
		return
	}

	result, err := database.ListCuratedOrdersForUser(userID(r),
		a.db,
		r.PathValue("id"),
		search,
		limit,
		offset,
	)

	if err != nil {
		universeFailure(w, "curated orders", err)
		return
	}

	if identity(r).Role == "reader" {
		for i := range result.Orders {
			result.Orders[i].SourcePath = ""
		}
	}
	writeJSON(w, 200, result)
}

// getCuratedOrder retrieves a bounded source sequence.
func (a *API) getCuratedOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(
		r.PathValue("id"), 10, 64,
	)

	if err != nil || id < 1 {
		writeError(w, 400, "Invalid catalog order ID")
		return
	}

	limit, offset, ok := catalogPagination(w, r, 48)

	if !ok {
		return
	}

	result, err := database.GetCuratedOrderForUser(userID(r),
		a.db, id, limit, offset,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Catalog order not found")
		return
	}

	if err != nil {
		log.Printf("Catalog order: %v", err)
		writeError(w, 500, "Unable to retrieve catalog order")
		return
	}

	if identity(r).Role == "reader" {
		result.Order.SourcePath = ""
	}
	writeJSON(w, 200, result)
}
