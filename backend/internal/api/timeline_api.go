package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"hermes/internal/database"
)

// registerTimelineRoutes registers the local reading universe endpoints.
func (a *API) registerTimelineRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/timelines/import/cbl", a.importCBL)
	mux.HandleFunc("PUT /api/timelines/{id}/entries/{entryId}", a.updateTimelineEntry)
	mux.HandleFunc("PUT /api/timelines/{id}/order", a.reorderTimelineEntries)
	mux.HandleFunc("GET /api/timelines", a.listTimelines)
	mux.HandleFunc("POST /api/timelines", a.createTimeline)
	mux.HandleFunc("GET /api/timelines/discover", a.discoverTimelines)
	mux.HandleFunc("GET /api/timelines/{id}", a.getTimeline)
	mux.HandleFunc("PUT /api/timelines/{id}", a.updateTimeline)
	mux.HandleFunc("DELETE /api/timelines/{id}", a.deleteTimeline)
	mux.HandleFunc("POST /api/timelines/{id}/entries", a.addTimelineEntry)
	mux.HandleFunc("DELETE /api/timelines/{id}/entries/{entryId}", a.removeTimelineEntry)
	mux.HandleFunc("POST /api/timelines/{id}/connections", a.addTimelineConnection)
	mux.HandleFunc("DELETE /api/timelines/{id}/connections/{connectionId}", a.removeTimelineConnection)
}

// decodeTimelineInput accepts one bounded, non-null JSON object.
func decodeTimelineInput[T any](
	w http.ResponseWriter,
	r *http.Request,
) (*T, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 128*1024)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input *T

	if err := decoder.Decode(&input); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, 413, "Timeline request too large")
		} else {
			writeError(w, 400, "Invalid timeline request")
		}
		return nil, false
	}

	if input == nil {
		writeError(w, 400, "Timeline request requires an object")
		return nil, false
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, 413, "Timeline request too large")
		} else {
			writeError(w, 400, "Unexpected timeline content")
		}
		return nil, false
	}

	return input, true
}

// timelineFailure maps known database errors to safe HTTP responses.
func timelineFailure(
	w http.ResponseWriter,
	operation string,
	err error,
) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Timeline or referenced item not found")
		return
	}

	// Existing database functions return these fixed domain errors.
	// Never forward arbitrary database error text to clients.
	switch err.Error() {
	case "connection endpoints must belong to the same timeline",
		"invalid entry title":
		writeError(w, 400, err.Error())
		return

	case "timeline connection already exists",
		"timeline entry limit reached",
		"timeline connection limit reached":
		writeError(w, 409, err.Error())
		return
	}

	log.Printf("Timeline %s: %v", operation, err)
	writeError(w, 500, "Unable to complete timeline operation")
}

// listTimelines returns paginated timeline summaries.
func (a *API) listTimelines(
	w http.ResponseWriter,
	r *http.Request,
) {
	limit := 100
	offset := 0
	query := r.URL.Query()

	if value := query.Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 500 {
			writeError(w, 400, "Invalid timeline limit")
			return
		}
		limit = parsed
	}

	if value := query.Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			writeError(w, 400, "Invalid timeline offset")
			return
		}
		offset = parsed
	}

	result, err := database.ListReadingTimelinesForUser(userID(r), a.db, limit, offset)
	if err != nil {
		timelineFailure(w, "list", err)
		return
	}

	writeJSON(w, 200, result)
}

// createTimeline creates an empty manually defined reading timeline.
func (a *API) createTimeline(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeTimelineInput[database.TimelineInput](w, r)
	if !ok {
		return
	}

	if err := database.ValidateTimelineInput(*input); err != nil {
		writeError(w, 400, err.Error())
		return
	}

	result, err := database.CreateReadingTimeline(a.db, *input)
	if err != nil {
		timelineFailure(w, "create", err)
		return
	}

	w.Header().Set("Location", "/api/timelines/"+result.ID)
	writeJSON(w, 201, result)
}

// getTimeline returns ordered entries, connections and reading progress.
func (a *API) getTimeline(
	w http.ResponseWriter,
	r *http.Request,
) {
	result, err := database.GetTimelineDetailForUser(userID(r),
		a.db, r.PathValue("id"),
	)

	if err != nil {
		timelineFailure(w, "get", err)
		return
	}

	writeJSON(w, 200, result)
}

// updateTimeline replaces editable timeline metadata.
func (a *API) updateTimeline(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeTimelineInput[database.TimelineInput](w, r)
	if !ok {
		return
	}

	if err := database.ValidateTimelineInput(*input); err != nil {
		writeError(w, 400, err.Error())
		return
	}

	result, err := database.UpdateReadingTimeline(
		a.db, r.PathValue("id"), *input,
	)

	if err != nil {
		timelineFailure(w, "update", err)
		return
	}

	writeJSON(w, 200, result)
}

// deleteTimeline removes timeline data without deleting source books.
func (a *API) deleteTimeline(
	w http.ResponseWriter,
	r *http.Request,
) {
	err := database.DeleteReadingTimeline(
		a.db, r.PathValue("id"),
	)

	if err != nil {
		timelineFailure(w, "delete", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// addTimelineEntry appends an owned book or a missing issue.
func (a *API) addTimelineEntry(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeTimelineInput[database.TimelineEntryInput](w, r)
	if !ok {
		return
	}

	if err := database.ValidateTimelineEntryInput(*input); err != nil {
		writeError(w, 400, err.Error())
		return
	}

	id, err := database.AddTimelineEntry(
		a.db, r.PathValue("id"), *input,
	)

	if err != nil {
		timelineFailure(w, "add entry", err)
		return
	}

	writeJSON(w, 201, map[string]string{"id": id})
}

// removeTimelineEntry removes an entry and its associated connections.
func (a *API) removeTimelineEntry(
	w http.ResponseWriter,
	r *http.Request,
) {
	err := database.RemoveTimelineEntry(
		a.db,
		r.PathValue("id"),
		r.PathValue("entryId"),
	)

	if err != nil {
		timelineFailure(w, "remove entry", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// addTimelineConnection creates an explicitly manual relationship.
func (a *API) addTimelineConnection(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeTimelineInput[database.TimelineConnectionInput](w, r)
	if !ok {
		return
	}

	if input.Provenance == "" {
		input.Provenance = "manual"
	}

	if input.Provenance != "manual" {
		writeError(w, 400, "New connections must have manual provenance")
		return
	}

	if err := database.ValidateTimelineConnection(*input); err != nil {
		writeError(w, 400, err.Error())
		return
	}

	timelineID := r.PathValue("id")

	// Check the parent separately so an unknown timeline returns 404.
	if _, err := database.GetReadingTimeline(a.db, timelineID); err != nil {
		timelineFailure(w, "connection parent", err)
		return
	}

	id, err := database.AddTimelineConnection(
		a.db, timelineID, *input,
	)

	if err != nil {
		timelineFailure(w, "add connection", err)
		return
	}

	writeJSON(w, 201, map[string]string{"id": id})
}

// removeTimelineConnection removes a relationship without deleting entries.
func (a *API) removeTimelineConnection(
	w http.ResponseWriter,
	r *http.Request,
) {
	err := database.RemoveTimelineConnection(
		a.db,
		r.PathValue("id"),
		r.PathValue("connectionId"),
	)

	if err != nil {
		timelineFailure(w, "remove connection", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// discoverTimelines returns local metadata suggestions without
// creating timelines or asserting fictional chronology.
func (a *API) discoverTimelines(
	w http.ResponseWriter,
	r *http.Request,
) {
	arcs, err := database.DiscoverStoryArcs(a.db)
	if err != nil {
		timelineFailure(w, "discover story arcs", err)
		return
	}

	orders, err := database.DiscoverLocalReadingOrders(a.db)
	if err != nil {
		timelineFailure(w, "discover reading orders", err)
		return
	}

	if arcs == nil {
		arcs = []database.StoryArcSuggestion{}
	}

	if orders == nil {
		orders = []database.LocalReadingOrder{}
	}

	writeJSON(w, 200, map[string]any{
		"storyArcs":     arcs,
		"readingOrders": orders,
	})
}
