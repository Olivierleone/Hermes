package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"hermes/internal/database"
)

// updateTimelineEntry replaces editable entry information
// while preserving its identity, position and relationships.
func (a *API) updateTimelineEntry(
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

	err := database.UpdateTimelineEntry(
		a.db,
		r.PathValue("id"),
		r.PathValue("entryId"),
		*input,
	)

	if err != nil {
		timelineFailure(w, "update entry", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// reorderTimelineEntries atomically changes the reading order
// and rejects changes based on stale entry sequences.
func (a *API) reorderTimelineEntries(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Two complete sequences of up to 10,000 identifiers
	// require a larger limit than ordinary metadata requests.
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input *database.TimelineReorderInput

	if err := decoder.Decode(&input); err != nil {
		var tooLarge *http.MaxBytesError

		if errors.As(err, &tooLarge) {
			writeError(w, 413, "Reading order request too large")
		} else {
			writeError(w, 400, "Invalid reading order request")
		}
		return
	}

	if input == nil {
		writeError(w, 400, "Reading order requires an object")
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		var tooLarge *http.MaxBytesError

		if errors.As(err, &tooLarge) {
			writeError(w, 413, "Reading order request too large")
		} else {
			writeError(w, 400, "Unexpected reading order content")
		}
		return
	}

	err := database.ReorderTimelineEntries(
		a.db,
		r.PathValue("id"),
		*input,
	)

	switch {
	case errors.Is(err, database.ErrInvalidTimelineOrder):
		writeError(w, 400, "Invalid reading order")
		return

	case errors.Is(err, database.ErrTimelineOrderConflict):
		writeError(w, 409, "Reading order changed; refresh and try again")
		return

	case err != nil:
		timelineFailure(w, "reorder entries", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
