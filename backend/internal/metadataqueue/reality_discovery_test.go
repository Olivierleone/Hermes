package metadataqueue

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// realityWorkerFixture creates isolated discovery
// attempt storage without accessing personal comics.
func realityWorkerFixture(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		filepath.Join(t.TempDir(), "reality-worker.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
CREATE TABLE reality_discovery_attempts (
    identity_key TEXT PRIMARY KEY,
    catalog_snapshot TEXT NOT NULL,
    rule_version INTEGER NOT NULL,
    status TEXT NOT NULL,
    checked_at INTEGER NOT NULL DEFAULT (unixepoch())
);
`)

	if err != nil {
		t.Fatal(err)
	}

	return db
}

// realityWorkerCandidates returns deterministic synthetic
// candidate identities for pagination tests.
func realityWorkerCandidates() []database.RealityDiscoveryCandidate {
	return []database.RealityDiscoveryCandidate{
		{Key: "a"},
		{Key: "b"},
		{Key: "c"},
		{Key: "d"},
	}
}

func TestRealityWorkerBatchLimit(t *testing.T) {
	result := pendingRealityCandidates(
		realityWorkerCandidates(),
		nil, "", 2,
	)

	if len(result) != 2 ||
		result[0].Key != "a" ||
		result[1].Key != "b" {
		t.Fatalf("unexpected batch: %+v", result)
	}
}

func TestRealityWorkerCursor(t *testing.T) {
	result := pendingRealityCandidates(
		realityWorkerCandidates(),
		nil, "b", 10,
	)

	if len(result) != 2 ||
		result[0].Key != "c" {
		t.Fatalf("unexpected cursor result: %+v", result)
	}
}

func TestRealityWorkerAttemptedExcluded(t *testing.T) {
	result := pendingRealityCandidates(
		realityWorkerCandidates(),
		map[string]bool{
			"a": true,
			"c": true,
		},
		"", 10,
	)

	if len(result) != 2 ||
		result[0].Key != "b" ||
		result[1].Key != "d" {
		t.Fatalf("completed identities repeated: %+v", result)
	}
}

func TestRealityWorkerPersistentAttempts(t *testing.T) {
	db := realityWorkerFixture(t)
	ctx := context.Background()

	err := saveRealityDiscoveryAttempts(
		ctx, db, "snapshot-v1",
		[]realityDiscoveryAttempt{
			{Key: "a", Status: "matched"},
			{Key: "b", Status: "missing"},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	attempted, err := loadRealityDiscoveryAttempts(
		ctx, db, "snapshot-v1",
	)

	if err != nil ||
		len(attempted) != 2 ||
		!attempted["a"] ||
		!attempted["b"] {
		t.Fatalf("attempt persistence failed: %+v %v",
			attempted, err)
	}
}

func TestRealityWorkerSnapshotChange(t *testing.T) {
	db := realityWorkerFixture(t)
	ctx := context.Background()

	err := saveRealityDiscoveryAttempts(
		ctx, db, "snapshot-v1",
		[]realityDiscoveryAttempt{
			{Key: "a", Status: "missing"},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	attempted, err := loadRealityDiscoveryAttempts(
		ctx, db, "snapshot-v2",
	)

	if err != nil || len(attempted) != 0 {
		t.Fatal("old snapshot blocked rediscovery")
	}
}

func TestRealityWorkerRuleChange(t *testing.T) {
	db := realityWorkerFixture(t)

	_, err := db.Exec(`
INSERT INTO reality_discovery_attempts (
    identity_key,
    catalog_snapshot,
    rule_version,
    status
)
VALUES ('a', 'snapshot-v1', 0, 'missing')
`)

	if err != nil {
		t.Fatal(err)
	}

	attempted, err := loadRealityDiscoveryAttempts(
		context.Background(),
		db,
		"snapshot-v1",
	)

	if err != nil || len(attempted) != 0 {
		t.Fatal("obsolete resolver blocked discovery")
	}
}

func TestRealityWorkerAttemptReplacement(t *testing.T) {
	db := realityWorkerFixture(t)
	ctx := context.Background()

	for _, snapshot := range []string{
		"snapshot-v1", "snapshot-v2",
	} {
		err := saveRealityDiscoveryAttempts(
			ctx, db, snapshot,
			[]realityDiscoveryAttempt{
				{Key: "a", Status: "matched"},
			},
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err := db.QueryRow(`
SELECT COUNT(*)
FROM reality_discovery_attempts
`).Scan(&count)

	if err != nil || count != 1 {
		t.Fatal("duplicate attempt rows created")
	}

	attempted, err := loadRealityDiscoveryAttempts(
		ctx, db, "snapshot-v2",
	)

	if err != nil || !attempted["a"] {
		t.Fatal("replacement snapshot not stored")
	}
}

func TestRealityWorkerCancellation(t *testing.T) {
	db := realityWorkerFixture(t)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	err := saveRealityDiscoveryAttempts(
		ctx, db, "snapshot-v1",
		[]realityDiscoveryAttempt{
			{Key: "a", Status: "matched"},
		},
	)

	if err == nil {
		t.Fatal("cancelled persistence continued")
	}
}

func TestRealityWorkerNoProvider(t *testing.T) {
	worker := New(nil)

	worker.discoverOfflineRealities(
		context.Background(),
	)
}

func TestRealityWorkerEmptyBatch(t *testing.T) {
	result := pendingRealityCandidates(
		realityWorkerCandidates(),
		nil, "", 0,
	)

	if len(result) != 0 {
		t.Fatal("zero-sized batch returned candidates")
	}
}
