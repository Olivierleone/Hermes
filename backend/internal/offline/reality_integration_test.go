package offline

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// TestRealityIntegrationCollectedOwnership verifies the
// complete path from catalog discovery to owned timeline
// placement using the production database schema.
func TestRealityIntegrationCollectedOwnership(t *testing.T) {
	ctx := context.Background()

	db, err := database.Open(
		filepath.Join(t.TempDir(), "integration.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	reference, _ := realityIdentityFixture()

	encoded, err := json.Marshal(reference)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
INSERT INTO books (
    id, title, path, relative_path,
    format, size, modified,
    page_count, available, library_id
)
VALUES (
    'integration-omnibus',
    'Integration Omnibus',
    '/fixture/integration.cbz',
    'integration.cbz',
    'cbz', 5000, 100,
    200, 1, 'default'
);

INSERT INTO collected_editions (
    book_id, source, reference,
    source_modified, source_size
)
VALUES (
    'integration-omnibus',
    'fixture', 'fixture', 100, 5000
);

INSERT INTO collected_edition_issues (
    book_id, position, match_key, reference_json
)
VALUES (
    'integration-omnibus',
    1, 'fixture-141', ?
);
`, string(encoded))

	if err != nil {
		t.Fatal(err)
	}

	candidates, err :=
		database.LoadRealityDiscoveryCandidates(db)

	if err != nil {
		t.Fatal(err)
	}

	if len(candidates) != 1 {
		t.Fatalf(
			"expected one collected issue, got %d",
			len(candidates),
		)
	}

	provider := realityMembershipFixture(t)

	identity, err := provider.ResolveIssueRealities(
		ctx, candidates[0].Reference,
	)

	if err != nil ||
		identity.Status != "matched" ||
		len(identity.Realities) != 2 {
		t.Fatalf(
			"catalog discovery failed: %+v %v",
			identity, err,
		)
	}

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil || len(batches) != 2 {
		t.Fatalf(
			"batch preparation failed: %+v %v",
			batches, err,
		)
	}

	imported, err := ImportRealityPlacementBatches(
		ctx, db, "integration-fixture", batches,
	)

	if err != nil || imported.Added != 2 {
		t.Fatalf(
			"placement import failed: %+v %v",
			imported, err,
		)
	}

	if _, err := database.ReconcileChronologyMatches(
		db,
	); err != nil {
		t.Fatal(err)
	}

	for _, continuity := range []string{
		"marvel-earth-616",
		"marvel-earth-811",
	} {
		result, err := database.GetChronologyByMode(
			db, continuity, 100, 0, "", "collection",
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(result.Nodes) != 1 ||
			result.MatchingPending {
			t.Fatalf(
				"%s ownership missing: %+v",
				continuity, result,
			)
		}

		node := result.Nodes[0]

		if node.BookID == nil ||
			*node.BookID != "integration-omnibus" ||
			!node.CollectedEdition ||
			node.MatchStatus != "matched" {
			t.Fatalf(
				"incorrect ownership: %+v", node,
			)
		}

		if node.FictionalStartYear != nil ||
			node.FictionalEndYear != nil ||
			node.Precision != "unknown" {
			t.Fatal("unsupported fictional date generated")
		}

		chronology, err :=
			database.GetChronologyByMode(
				db, continuity, 100, 0, "",
				"chronology",
			)

		if err != nil || chronology.Total != 0 {
			t.Fatal(
				"membership leaked into fictional chronology",
			)
		}

		issues, err :=
			database.GetChronologyByMode(
				db, continuity, 100, 0, "",
				"sequence",
			)

		if err != nil || issues.Total != 1 {
			t.Fatal("issue membership missing")
		}
	}

	// Repeated imports must preserve the existing
	// placements without creating duplicates.
	repeated, err := ImportRealityPlacementBatches(
		ctx, db, "integration-fixture", batches,
	)

	if err != nil ||
		repeated.Added != 0 ||
		repeated.Existing != 2 {
		t.Fatalf(
			"repeated import duplicated data: %+v %v",
			repeated, err,
		)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*)
FROM chronology_placements
WHERE source_id = ?
`, AutomaticRealitySourceID).Scan(&count)

	if err != nil || count != 2 {
		t.Fatalf(
			"unexpected placement count: %d %v",
			count, err,
		)
	}

	// Verify that replacing the source archive invalidates
	// the previous ownership association.
	_, err = db.Exec(`
UPDATE books
SET modified = modified + 1
WHERE id = 'integration-omnibus'
`)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := database.ReconcileChronologyMatches(
		db,
	); err != nil {
		t.Fatal(err)
	}

	result, err := database.GetChronologyByMode(
		db, "marvel-earth-616",
		100, 0, "", "collection",
	)

	if err != nil || result.Total != 0 {
		t.Fatal("stale collection ownership retained")
	}

	var integrity string

	err = db.QueryRow(
		"PRAGMA integrity_check",
	).Scan(&integrity)

	if err != nil || integrity != "ok" {
		t.Fatalf(
			"database integrity failed: %s %v",
			integrity, err,
		)
	}

	rows, err := db.Query(
		"PRAGMA foreign_key_check",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer rows.Close()

	if rows.Next() {
		t.Fatal("foreign key violation")
	}

	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	t.Log("Original issue discovered inside collection")
	t.Log("Two documented reality placements imported")
	t.Log("Owned issue links verified")
	t.Log("Fictional chronology preserved")
	t.Log("Repeated imports created no duplicates")
	t.Log("Stale ownership correctly invalidated")
	t.Log("Database integrity verified")
}
