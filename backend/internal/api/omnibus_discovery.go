package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"time"

	"hermes/internal/activity"
	"hermes/internal/database"
	"hermes/internal/omnibus"
)

const (
	omnibusDiscoveryBatch         = 8
	omnibusDiscoveryBacklog       = 32
	omnibusDiscoveryInterval      = 15 * time.Second
	omnibusDiscoverySweepInterval = 5 * time.Minute
	omnibusDiscoveryBudget        = 250 * time.Millisecond
)

type omnibusDiscoveryState struct {
	cursor string
	next   time.Time
}

// Automatic discovery is experimental and disabled by default.
func automaticOmnibusDiscoveryEnabled() bool {
	return os.Getenv("HERMES_OMNIBUS_AUTO") == "1"
}

// discoverOmnibusJobs runs within the existing metadata
// exclusion gate. It never creates another analysis worker.
func (a *API) discoverOmnibusJobs(
	ctx context.Context,
	state *omnibusDiscoveryState,
) {
	if !automaticOmnibusDiscoveryEnabled() ||
		ctx.Err() != nil ||
		activity.Reader.Busy() ||
		time.Now().Before(state.next) {
		return
	}

	state.next = time.Now().Add(omnibusDiscoveryInterval)

	queued, err := database.CountQueuedOmnibusJobs(ctx, a.db)

	if err != nil {
		log.Printf("Omnibus discovery queue count: %v", err)
		return
	}

	if queued >= omnibusDiscoveryBacklog {
		return
	}

	ids, err := database.DiscoverOmnibusBooks(
		ctx,
		a.db,
		state.cursor,
		omnibusDiscoveryBatch,
	)

	if err != nil {
		log.Printf("Omnibus discovery: %v", err)
		return
	}

	if len(ids) == 0 {
		state.cursor = ""
		state.next = time.Now().Add(
			omnibusDiscoverySweepInterval,
		)
		return
	}

	started := time.Now()

	for _, id := range ids {
		if ctx.Err() != nil ||
			activity.Reader.Busy() ||
			time.Since(started) >= omnibusDiscoveryBudget ||
			queued >= omnibusDiscoveryBacklog {
			return
		}

		book, err := database.GetBook(a.db, id)

		if err != nil {
			state.cursor = id
			continue
		}

		job, err := database.GetOmnibusAnalysis(
			ctx, a.db, id,
		)

		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			log.Printf("Omnibus discovery job lookup: %v", err)
			return
		}

		exists := err == nil

		// Never replace an active worker's checkpoint.
		if exists && (job.Status == "pending" ||
			job.Status == "running") {
			state.cursor = id
			continue
		}

		fingerprint := a.analysisFingerprint(book)

		if ctx.Err() != nil || activity.Reader.Busy() {
			return
		}

		// Reuse unchanged results. Failed jobs require
		// explicit retry or changed recognition inputs.
		if exists &&
			job.Fingerprint == fingerprint &&
			job.Version == omnibus.DetectorVersion {
			state.cursor = id
			continue
		}

		err = database.ScheduleOmnibusAnalysis(
			ctx,
			a.db,
			id,
			fingerprint,
			omnibus.DetectorVersion,
		)

		if errors.Is(err, database.ErrAnalysisLimit) {
			return
		}

		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				state.cursor = id
				continue
			}

			log.Printf("Omnibus discovery scheduling: %v", err)
			return
		}

		queued++
		state.cursor = id
	}
}
