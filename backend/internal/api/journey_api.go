package api

import (
	"database/sql"
	"errors"
	"hermes/internal/database"
	"net/http"
	"strconv"
)

func (a *API) registerJourneyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/catalog/orders/{id}/journey", a.startJourney)
	mux.HandleFunc("GET /api/journeys/{id}", a.getJourney)
	mux.HandleFunc("GET /api/journeys/{id}/position", a.journeyPosition)
	mux.HandleFunc("PUT /api/journeys/{id}/state", a.setJourneyState)
	mux.HandleFunc("PUT /api/journeys/{id}/resume/{step}", a.saveJourneyResume)
	mux.HandleFunc("GET /api/issues/{id}/editions", a.issueEditions)
	mux.HandleFunc("PUT /api/issues/{id}/segments", a.saveIssueSegment)
	mux.HandleFunc("PUT /api/issues/{id}/cover", a.saveIssueCoverPage)
	mux.HandleFunc("GET /api/issues/{id}/cover", a.issueCover)
	mux.HandleFunc("PUT /api/issues/{id}/artwork", a.issueArtwork)
	mux.HandleFunc("DELETE /api/issues/{id}/artwork", a.issueArtwork)
	mux.HandleFunc("GET /api/chronology/{id}/cover", a.chronologyIssueCover)
	mux.HandleFunc("POST /api/books/{id}/issues/prepare", a.collectionIssues)
	mux.HandleFunc("POST /api/books/{id}/collection/confirm", a.confirmCollectionFamily)
	mux.HandleFunc("GET /api/books/{id}/collection/identity", a.collectionIdentity)

	mux.HandleFunc("POST /api/books/{id}/analysis", a.omnibusAnalysis)
	mux.HandleFunc("GET /api/books/{id}/analysis", a.omnibusAnalysis)
	mux.HandleFunc("GET /api/books/{id}/analysis/artwork", a.omnibusArtworkCatalog)
	mux.HandleFunc("POST /api/books/{id}/analysis/artwork", a.omnibusArtworkCatalog)

}

func (a *API) saveJourneyResume(w http.ResponseWriter, r *http.Request) {
	var resume database.JourneyResume
	if !decodeAuth(w, r, &resume) {
		return
	}
	if err := database.SaveJourneyResume(r.Context(), a.db, userID(r), r.PathValue("id"), r.PathValue("step"), resume); err != nil {
		journeyFailure(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *API) collectionIssues(w http.ResponseWriter, r *http.Request) {
	_, offset, ok := catalogPagination(w, r, 48)
	if !ok {
		return
	}
	result, total, err := database.PrepareCollectionIssuesPage(r.Context(), a.db, userID(r), r.PathValue("id"), offset)
	if err != nil {
		journeyFailure(w, err)
		return
	}
	w.Header().Set("X-Hermes-Total-Issues", strconv.Itoa(total))
	writeJSON(w, 200, result)
}

func (a *API) journeyPosition(w http.ResponseWriter, r *http.Request) {
	position, err := database.JourneyPosition(r.Context(), a.db, userID(r), r.PathValue("id"), r.URL.Query().Get("step"), r.URL.Query().Get("direction"))
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 200, map[string]any{"position": nil})
		return
	}
	if err != nil {
		journeyFailure(w, err)
		return
	}
	writeJSON(w, 200, map[string]int{"position": position})
}
func journeyFailure(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Journey or issue unavailable")
		return
	}
	if errors.Is(err, database.ErrJourneyInput) {
		writeError(w, 400, "Invalid or conflicting journey mapping")
		return
	}
	writeError(w, 500, "Unable to access journey")
}
func (a *API) startJourney(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, 400, "Invalid order")
		return
	}
	key, err := database.StartCatalogJourney(r.Context(), a.db, userID(r), id)
	if err != nil {
		journeyFailure(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"id": key})
}
func (a *API) getJourney(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := catalogPagination(w, r, 48)
	if !ok {
		return
	}
	j, err := database.GetJourney(r.Context(), a.db, userID(r), r.PathValue("id"), offset, limit)
	if err != nil {
		journeyFailure(w, err)
		return
	}
	writeJSON(w, 200, j)
}
func (a *API) setJourneyState(w http.ResponseWriter, r *http.Request) {
	var body struct {
		StepID string `json:"stepId"`
		Action string `json:"action"`
		BookID string `json:"bookId"`
	}
	if !decodeAuth(w, r, &body) {
		return
	}
	if len(body.StepID) != 64 {
		writeError(w, 400, "Invalid step")
		return
	}
	if err := database.SetJourneyState(r.Context(), a.db, userID(r), r.PathValue("id"), body.StepID, body.Action, body.BookID); err != nil {
		journeyFailure(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
func (a *API) issueEditions(w http.ResponseWriter, r *http.Request) {
	editions, err := database.GetIssueEditions(r.Context(), a.db, r.PathValue("id"))
	if err != nil {
		journeyFailure(w, err)
		return
	}
	writeJSON(w, 200, editions)
}
func (a *API) saveIssueSegment(w http.ResponseWriter, r *http.Request) {
	var body database.IssueEdition
	if !decodeAuth(w, r, &body) {
		return
	}
	if err := database.SaveIssueSegment(r.Context(), a.db, r.PathValue("id"), body); err != nil {
		journeyFailure(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *API) saveIssueCoverPage(w http.ResponseWriter, r *http.Request) {
	var body database.IssueCoverPageOverride

	if !decodeAuth(w, r, &body) {
		return
	}

	if err := database.SaveIssueCoverPage(
		r.Context(), a.db, r.PathValue("id"), body,
	); err != nil {
		journeyFailure(w, err)
		return
	}

	writeJSON(w, 200, map[string]bool{"ok": true})
}
