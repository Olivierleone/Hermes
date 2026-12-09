package metadataqueue

import (
	"context"
	"database/sql"
	"log"
	"time"

	"hermes/internal/activity"
	"hermes/internal/database"
	"hermes/internal/offline"
)

const (
	realityDiscoveryVersion  = 1
	realityDiscoveryBatch    = 64
	realityDiscoveryBudget   = 500 * time.Millisecond
	realityDiscoveryInterval = 15 * time.Second
	realityDiscoveryRetry    = time.Minute
	realityDiscoveryIdle     = 5 * time.Minute
)

// realityDiscoveryAttempt describes a completed catalog
// lookup that can be skipped until its source changes.
type realityDiscoveryAttempt struct {
	Key    string
	Status string
}

// loadRealityDiscoveryAttempts retrieves completed
// identities for the current catalog and resolver version.
func loadRealityDiscoveryAttempts(
	ctx context.Context,
	db *sql.DB,
	snapshot string,
) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `
SELECT identity_key
FROM reality_discovery_attempts
WHERE catalog_snapshot = ?
  AND rule_version = ?
`, snapshot, realityDiscoveryVersion)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make(map[string]bool)

	for rows.Next() {
		var key string

		if err := rows.Scan(&key); err != nil {
			return nil, err
		}

		result[key] = true
	}

	return result, rows.Err()
}

// pendingRealityCandidates selects a bounded page of
// identities that have not completed catalog discovery.
func pendingRealityCandidates(
	candidates []database.RealityDiscoveryCandidate,
	attempted map[string]bool,
	cursor string,
	limit int,
) []database.RealityDiscoveryCandidate {
	if limit <= 0 {
		return nil
	}

	result := make(
		[]database.RealityDiscoveryCandidate,
		0, limit,
	)

	for _, candidate := range candidates {
		if candidate.Key == "" ||
			candidate.Key <= cursor ||
			attempted[candidate.Key] {
			continue
		}

		result = append(result, candidate)

		if len(result) >= limit {
			break
		}
	}

	return result
}

// saveRealityDiscoveryAttempts records completed lookups
// only after their generated placements have been imported.
func saveRealityDiscoveryAttempts(
	ctx context.Context,
	db *sql.DB,
	snapshot string,
	attempts []realityDiscoveryAttempt,
) error {
	if len(attempts) == 0 {
		return nil
	}

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	statement, err := tx.PrepareContext(ctx, `
INSERT INTO reality_discovery_attempts (
    identity_key,
    catalog_snapshot,
    rule_version,
    status
)
VALUES (?, ?, ?, ?)

ON CONFLICT(identity_key) DO UPDATE SET
    catalog_snapshot = excluded.catalog_snapshot,
    rule_version = excluded.rule_version,
    status = excluded.status,
    checked_at = unixepoch()
`)

	if err != nil {
		return err
	}

	defer statement.Close()

	for _, attempt := range attempts {
		if _, err := statement.ExecContext(
			ctx,
			attempt.Key,
			snapshot,
			realityDiscoveryVersion,
			attempt.Status,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// discoverOfflineRealities connects original comic
// identities to documented offline reality memberships.
//
// Discovery is reader-aware, bounded between lookups,
// and does not open or modify source comic archives.
func (w *Worker) discoverOfflineRealities(
	ctx context.Context,
) {
	if w.offlineProvider == nil ||
		ctx.Err() != nil ||
		activity.Reader.Busy() ||
		time.Now().Before(w.realityDiscoveryNext) {
		return
	}

	if !activity.Background.TryBeginMetadata() {
		return
	}

	defer activity.Background.EndMetadata()

	if activity.Reader.Busy() {
		return
	}

	w.realityDiscoveryNext = time.Now().Add(
		realityDiscoveryInterval,
	)

	available, err := w.offlineProvider.HasRealityCatalog(ctx)

	if err != nil || !available {
		if err != nil && ctx.Err() == nil {
			log.Printf(
				"Reality catalog availability: %v",
				err,
			)
		}

		w.realityDiscoveryNext = time.Now().Add(
			realityDiscoveryIdle,
		)

		return
	}

	started := time.Now()
	snapshot := w.offlineProvider.Snapshot

	candidates, err := database.LoadRealityDiscoveryCandidates(
		w.db,
	)

	if err != nil {
		log.Printf(
			"Reality candidate discovery: %v", err,
		)

		w.realityDiscoveryNext = time.Now().Add(
			realityDiscoveryRetry,
		)

		return
	}

	attempted, err := loadRealityDiscoveryAttempts(
		ctx, w.db, snapshot,
	)

	if err != nil {
		log.Printf(
			"Reality discovery attempts: %v", err,
		)

		w.realityDiscoveryNext = time.Now().Add(
			realityDiscoveryRetry,
		)

		return
	}

	pending := pendingRealityCandidates(
		candidates,
		attempted,
		w.realityDiscoveryCursor,
		realityDiscoveryBatch,
	)

	if len(pending) == 0 {
		hadCursor := w.realityDiscoveryCursor != ""

		w.realityDiscoveryCursor = ""

		delay := realityDiscoveryIdle

		if hadCursor {
			delay = realityDiscoveryRetry
		}

		w.realityDiscoveryNext = time.Now().Add(delay)

		return
	}

	identities := make(
		[]offline.RealityIdentityResult,
		0, len(pending),
	)

	attempts := make(
		[]realityDiscoveryAttempt,
		0, len(pending),
	)

	nextCursor := w.realityDiscoveryCursor
	checked := 0

	for _, candidate := range pending {
		if ctx.Err() != nil ||
			activity.Reader.Busy() ||
			time.Since(started) >= realityDiscoveryBudget {
			break
		}

		lookupCtx, cancel := context.WithTimeout(
			ctx, 2*time.Second,
		)

		identity, err :=
			w.offlineProvider.ResolveIssueRealities(
				lookupCtx,
				candidate.Reference,
			)

		cancel()

		nextCursor = candidate.Key
		checked++

		if err != nil {
			if ctx.Err() == nil {
				log.Printf(
					"Reality lookup %s #%s: %v",
					candidate.Reference.Series,
					candidate.Reference.Number,
					err,
				)
			}

			// Transient errors remain eligible for retry.
			continue
		}

		if identity.Status == "matched" {
			identities = append(
				identities, identity,
			)
		}

		attempts = append(
			attempts,
			realityDiscoveryAttempt{
				Key:    candidate.Key,
				Status: identity.Status,
			},
		)
	}

	// Never publish a new batch after reader activity
	// has resumed or server shutdown has started.
	if ctx.Err() != nil || activity.Reader.Busy() {
		return
	}

	batches, err :=
		offline.PrepareRealityPlacementBatches(
			identities,
		)

	if err != nil {
		log.Printf(
			"Reality batch preparation: %v", err,
		)
		return
	}

	imported, err :=
		offline.ImportRealityPlacementBatches(
			ctx,
			w.db,
			snapshot,
			batches,
		)

	if err != nil {
		log.Printf(
			"Reality batch import: %v", err,
		)

		w.realityDiscoveryNext = time.Now().Add(
			realityDiscoveryRetry,
		)

		return
	}

	if err := saveRealityDiscoveryAttempts(
		ctx, w.db, snapshot, attempts,
	); err != nil {
		log.Printf(
			"Reality discovery persistence: %v", err,
		)
		return
	}

	w.realityDiscoveryCursor = nextCursor

	if checked > 0 {
		log.Printf(
			"Reality discovery: %d checked, %d identified, "+
				"%d new placements, %d existing, %s",
			checked,
			len(identities),
			imported.Added,
			imported.Existing,
			time.Since(started),
		)
	}
}
