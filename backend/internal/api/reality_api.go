package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"hermes/internal/database"
	"hermes/internal/offline"
)

// SetOfflineProvider attaches the optional metadata
// provider during server initialization, before serving HTTP.
func (a *API) SetOfflineProvider(
	provider *offline.Provider,
) {
	a.offlineProvider = provider
}

// realityPagination validates bounded catalog requests.
func realityPagination(
	r *http.Request,
) (int, int, error) {
	limit := 48
	offset := 0

	query := r.URL.Query()

	if query.Has("limit") {
		value, err := strconv.Atoi(query.Get("limit"))

		if err != nil || value < 1 || value > 200 {
			return 0, 0, offline.ErrInvalidRealityQuery
		}

		limit = value
	}

	if query.Has("offset") {
		value, err := strconv.Atoi(query.Get("offset"))

		if err != nil || value < 0 {
			return 0, 0, offline.ErrInvalidRealityQuery
		}

		offset = value
	}

	return limit, offset, nil
}

// realityFailure maps internal errors to safe API responses.
func realityFailure(
	w http.ResponseWriter,
	err error,
) {
	switch {
	case errors.Is(err, context.Canceled):
		return

	case errors.Is(err, offline.ErrInvalidRealityQuery):
		writeError(w, 400, "Invalid reality query")

	case errors.Is(err, offline.ErrRealityCatalogUnavailable):
		writeError(w, 503, "Offline reality catalog unavailable")

	case errors.Is(err, sql.ErrNoRows):
		writeError(w, 404, "Reality not found")

	default:
		log.Printf("Reality catalog: %v", err)
		writeError(w, 500, "Unable to retrieve reality catalog")
	}
}

// listRealities exposes the optional offline reality catalog.
func (a *API) listRealities(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if a.offlineProvider == nil {
		realityFailure(
			w, offline.ErrRealityCatalogUnavailable,
		)
		return
	}

	limit, offset, err := realityPagination(r)

	if err != nil {
		realityFailure(w, err)
		return
	}

	franchise := strings.ToLower(
		strings.TrimSpace(r.URL.Query().Get("franchise")),
	)

	result, err := a.offlineProvider.ListRealities(
		r.Context(),
		franchise,
		limit,
		offset,
	)

	if err != nil {
		realityFailure(w, err)
		return
	}

	lore, err := database.ListRealityLore(
		r.Context(), a.db, franchise,
	)
	if err != nil {
		realityFailure(w, err)
		return
	}

	designations := make([]string, 0, len(result))
	for _, reality := range result {
		designations = append(
			designations, reality.Designation,
		)
	}

	artwork, err := database.EnsureRealityArtwork(
		r.Context(), a.db, franchise, designations,
	)
	if err != nil {
		realityFailure(w, err)
		return
	}

	type enrichedReality struct {
		ArtworkKey string `json:"artworkKey,omitempty"`
		offline.Reality
		Lore *database.RealityLore `json:"lore,omitempty"`
	}

	enriched := make([]enrichedReality, 0, len(result))

	for _, reality := range result {
		entry := enrichedReality{
			Reality: reality,
			ArtworkKey: artwork[strings.ToLower(
				strings.TrimSpace(reality.Designation),
			)],
		}

		for designation, item := range lore {
			if strings.EqualFold(
				strings.TrimSpace(reality.Designation),
				designation,
			) {
				copy := item
				entry.Lore = &copy
				break
			}
		}

		enriched = append(enriched, entry)
	}

	writeJSON(w, 200, enriched)
}

// RealityIssueEntry combines documented comic identity
// with current local ownership, without inferring chronology.
type RealityIssueEntry struct {
	offline.RealityIssue
	Ownership database.RealityOwnership `json:"ownership"`
}

// RealityIssuesResponse exposes a bounded reality membership
// page with current library ownership.
type RealityIssuesResponse struct {
	RealityID int64               `json:"realityId"`
	Issues    []RealityIssueEntry `json:"issues"`
	Total     int                 `json:"total"`
	Limit     int                 `json:"limit"`
	Offset    int                 `json:"offset"`
}

// realityPublicationYear extracts only a valid publication
// year from GCD metadata. It is never a fictional year.
func realityPublicationYear(value string) *int {
	if len(value) < 4 {
		return nil
	}

	year, err := strconv.Atoi(value[:4])

	if err != nil || year < 1 || year > 9999 {
		return nil
	}

	return &year
}

// listRealityIssues retrieves catalog identities and
// conservatively resolves their current local ownership.
func (a *API) listRealityIssues(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if a.offlineProvider == nil {
		realityFailure(
			w, offline.ErrRealityCatalogUnavailable,
		)
		return
	}

	limit, offset, err := realityPagination(r)

	if err != nil {
		realityFailure(w, err)
		return
	}

	id, err := strconv.ParseInt(
		r.PathValue("id"), 10, 64,
	)

	if err != nil || id < 1 {
		realityFailure(w, offline.ErrInvalidRealityQuery)
		return
	}

	page, err := a.offlineProvider.ListRealityIssues(
		r.Context(), id, limit, offset,
	)

	if err != nil {
		realityFailure(w, err)
		return
	}

	references := make(
		[]database.ComicReference, len(page.Issues),
	)

	for index, issue := range page.Issues {
		references[index] = database.ComicReference{
			Series:     issue.Series,
			Number:     issue.Number,
			NumberKind: "unknown",
			Publisher:  issue.Publisher,
			StartYear:  issue.StartYear,
			PublicationYear: realityPublicationYear(
				issue.PublicationDate,
			),
		}
	}

	ownership, err := database.MatchRealityReferencesForUser(userID(r),
		r.Context(), a.db, references,
	)

	if err != nil {
		realityFailure(w, err)
		return
	}

	result := RealityIssuesResponse{
		RealityID: id,
		Total:     page.Total,
		Limit:     page.Limit,
		Offset:    page.Offset,
		Issues: make(
			[]RealityIssueEntry, 0, len(page.Issues),
		),
	}

	for index, issue := range page.Issues {
		result.Issues = append(
			result.Issues,
			RealityIssueEntry{
				RealityIssue: issue,
				Ownership:    ownership[index],
			},
		)
	}

	writeJSON(w, 200, result)
}
