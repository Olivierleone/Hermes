package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"hermes/internal/database"
	"hermes/internal/offline"
)

// Limit expensive reality calculations independently of
// reader requests and archive processing.
var realityStatisticsSlot = make(chan struct{}, 1)

const realityStatisticsTimeout = 30 * time.Second

// realityStatistics calculates account-specific coverage
// for one documented reality without opening archives.
func (a *API) realityStatistics(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	account := userID(r)

	if account == "" {
		writeError(w, http.StatusUnauthorized,
			"Authentication required")
		return
	}

	id, err := strconv.ParseInt(
		r.PathValue("id"), 10, 64,
	)

	if err != nil || id < 1 {
		realityFailure(w, offline.ErrInvalidRealityQuery)
		return
	}

	if a.offlineProvider == nil {
		realityFailure(w, offline.ErrRealityCatalogUnavailable)
		return
	}

	if r.Context().Err() != nil {
		return
	}

	// Do not accumulate expensive queued calculations.
	select {
	case realityStatisticsSlot <- struct{}{}:
		defer func() {
			<-realityStatisticsSlot
		}()
	case <-r.Context().Done():
		return
	default:
		w.Header().Set("Retry-After", "2")
		writeError(w, http.StatusServiceUnavailable,
			"Reality statistics calculation is busy")
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(), realityStatisticsTimeout,
	)
	defer cancel()

	// Check catalog availability and reality identity
	// before loading the local ownership snapshot.
	page, err := a.offlineProvider.ListRealityIssues(
		ctx, id, 1, 0,
	)

	if err != nil {
		realityStatisticsFailure(w, ctx, err)
		return
	}

	if page.Total > realityStatisticsIssueLimit {
		realityStatisticsFailure(
			w, ctx, errRealityStatisticsLimit,
		)
		return
	}

	// Empty realities require no library matching work.
	if page.Total == 0 {
		if err := ctx.Err(); err != nil {
			realityStatisticsFailure(w, ctx, err)
			return
		}

		writeJSON(w, http.StatusOK, RealityStatistics{
			RealityID: id,
		})
		return
	}

	snapshot, err := database.LoadRealityOwnershipSnapshot(
		ctx, a.db, account,
	)

	if err != nil {
		realityStatisticsFailure(w, ctx, err)
		return
	}

	result, err := aggregateRealityStatistics(
		ctx, a.offlineProvider, snapshot, id,
	)

	if err != nil {
		realityStatisticsFailure(w, ctx, err)
		return
	}

	if err := ctx.Err(); err != nil {
		realityStatisticsFailure(w, ctx, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// realityStatisticsFailure exposes safe errors without
// returning incomplete statistics or internal SQL details.
func realityStatisticsFailure(
	w http.ResponseWriter,
	ctx context.Context,
	err error,
) {
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return

	case errors.Is(ctx.Err(), context.DeadlineExceeded),
		errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout,
			"Reality statistics calculation timed out")

	case errors.Is(err, errRealityStatisticsLimit):
		writeError(w, http.StatusUnprocessableEntity,
			"Reality exceeds the supported statistics limit")

	default:
		realityFailure(w, err)
	}
}
