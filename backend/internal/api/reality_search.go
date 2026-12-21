package api

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"hermes/internal/database"
	"hermes/internal/offline"
)

// searchRealities searches the complete franchise catalog
// without changing the legacy reality discovery response.
func (a *API) searchRealities(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if a.offlineProvider == nil {
		realityFailure(w, offline.ErrRealityCatalogUnavailable)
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

	search := strings.TrimSpace(
		r.URL.Query().Get("search"),
	)

	if (franchise != "marvel" && franchise != "dc") ||
		!utf8.ValidString(search) ||
		utf8.RuneCountInString(search) > 200 {
		realityFailure(w, offline.ErrInvalidRealityQuery)
		return
	}

	lore, err := database.ListRealityLore(
		r.Context(), a.db, franchise,
	)
	if err != nil {
		realityFailure(w, err)
		return
	}

	aliases := make([]string, 0)

	if search != "" {
		normalized := strings.ToLower(search)

		for designation, item := range lore {
			if strings.Contains(
				strings.ToLower(item.AlternateName),
				normalized,
			) {
				aliases = append(aliases, designation)
			}
		}
	}

	page, err := a.offlineProvider.SearchRealities(
		r.Context(),
		franchise,
		search,
		aliases,
		limit,
		offset,
	)
	if err != nil {
		realityFailure(w, err)
		return
	}

	designations := make([]string, 0, len(page.Realities))

	for _, reality := range page.Realities {
		designations = append(
			designations, reality.Designation,
		)
	}

	artwork := make(map[string]string)

	if len(designations) > 0 {
		artwork, err = database.EnsureRealityArtwork(
			r.Context(), a.db, franchise, designations,
		)
		if err != nil {
			realityFailure(w, err)
			return
		}
	}

	type enrichedReality struct {
		offline.Reality
		ArtworkKey string                `json:"artworkKey,omitempty"`
		Lore       *database.RealityLore `json:"lore,omitempty"`
	}

	type response struct {
		Realities []enrichedReality `json:"realities"`
		Total     int               `json:"total"`
		Limit     int               `json:"limit"`
		Offset    int               `json:"offset"`
	}

	result := response{
		Realities: make([]enrichedReality, 0, len(page.Realities)),
		Total:     page.Total,
		Limit:     page.Limit,
		Offset:    page.Offset,
	}

	normalizedLore := make(map[string]database.RealityLore)

	for designation, item := range lore {
		normalizedLore[strings.ToLower(
			strings.TrimSpace(designation),
		)] = item
	}

	for _, reality := range page.Realities {
		key := strings.ToLower(
			strings.TrimSpace(reality.Designation),
		)

		entry := enrichedReality{
			Reality:    reality,
			ArtworkKey: artwork[key],
		}

		if item, exists := normalizedLore[key]; exists {
			copy := item
			entry.Lore = &copy
		}

		result.Realities = append(result.Realities, entry)
	}

	writeJSON(w, http.StatusOK, result)
}
