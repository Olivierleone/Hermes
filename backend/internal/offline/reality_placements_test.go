package offline

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// automaticPlacementFixture creates a synthetic
// documented original issue and reality association.
func automaticPlacementFixture() (
	RealityIdentityResult, Reality,
) {
	reference, candidate := realityIdentityFixture()

	reality := Reality{
		ID:          1,
		Franchise:   "marvel",
		Name:        "Main reality",
		Designation: "Earth-616",
	}

	return RealityIdentityResult{
		Status:    "matched",
		IssueID:   candidate.ID,
		Reference: reference,
		Realities: []Reality{reality},
	}, reality
}

func TestAutomaticRealityMainIdentity(t *testing.T) {
	_, reality := automaticPlacementFixture()

	id, name, valid := realityContinuityIdentity(
		reality,
	)

	if !valid ||
		id != "marvel-earth-616" ||
		name != "Earth-616" {
		t.Fatalf("unexpected continuity: %s %s %v",
			id, name, valid)
	}
}

func TestAutomaticRealityAlternateIdentity(t *testing.T) {
	_, reality := automaticPlacementFixture()
	reality.Designation = "Earth-1610"

	id, _, valid := realityContinuityIdentity(
		reality,
	)

	if !valid || id != "marvel-earth-1610" {
		t.Fatalf("unexpected reality: %s", id)
	}
}

func TestAutomaticRealityInvalidDesignation(t *testing.T) {
	_, reality := automaticPlacementFixture()

	for _, designation := range []string{
		"",
		"Unknown",
		"Earth-",
		"../Earth-616",
		"Earth-616 and Earth-811",
	} {
		reality.Designation = designation

		if _, _, valid := realityContinuityIdentity(
			reality,
		); valid {
			t.Fatalf("invalid designation accepted: %s",
				designation)
		}
	}
}

func TestAutomaticRealityDCMappingDeferred(t *testing.T) {
	_, reality := automaticPlacementFixture()

	reality.Franchise = "dc"
	reality.Designation = "Earth-2"

	if _, _, valid := realityContinuityIdentity(
		reality,
	); valid {
		t.Fatal("unreviewed DC mapping accepted")
	}
}

func TestAutomaticRealityItemHasNoFictionalDate(t *testing.T) {
	identity, reality := automaticPlacementFixture()

	item, valid := automaticRealityItem(
		identity, reality,
	)

	if !valid ||
		item.Precision != "unknown" ||
		item.FictionalStartYear != nil ||
		item.FictionalEndYear != nil ||
		item.RelativeOrder != nil ||
		item.EraID != "" {
		t.Fatalf("fictional date inferred: %+v", item)
	}

	if item.Comic.PublicationYear == nil ||
		*item.Comic.PublicationYear != 1981 {
		t.Fatal("publication identity lost")
	}
}

func TestAutomaticRealityItemStableKey(t *testing.T) {
	identity, reality := automaticPlacementFixture()

	first, _ := automaticRealityItem(
		identity, reality,
	)

	second, _ := automaticRealityItem(
		identity, reality,
	)

	if first.Key != "gcd-issue-100" ||
		first.Key != second.Key {
		t.Fatal("unstable placement identity")
	}
}

func TestAutomaticRealityUnresolvedIdentity(t *testing.T) {
	identity, reality := automaticPlacementFixture()

	identity.Status = "ambiguous"

	if _, valid := automaticRealityItem(
		identity, reality,
	); valid {
		t.Fatal("unresolved issue accepted")
	}
}

// automaticPlacementDatabase creates isolated continuity
// and placement storage for duplicate detection tests.
func automaticPlacementDatabase(
	t *testing.T,
) *sql.DB {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		filepath.Join(t.TempDir(), "placements.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
CREATE TABLE universe_continuities (
    id TEXT PRIMARY KEY,
    universe_id TEXT,
    name TEXT,
    description TEXT,
    calendar TEXT,
    UNIQUE(universe_id, name)
);

CREATE TABLE chronology_placements (
    continuity_id TEXT,
    series_name TEXT,
    issue_number TEXT,
    publisher TEXT,
    number_kind TEXT,
    series_start_year INTEGER,
    publication_year INTEGER
);
`)

	if err != nil {
		t.Fatal(err)
	}

	return db
}

func TestAutomaticRealityPreservesContinuity(t *testing.T) {
	db := automaticPlacementDatabase(t)
	_, reality := automaticPlacementFixture()

	_, err := db.Exec(`
INSERT INTO universe_continuities
VALUES (
    'marvel-earth-616',
    'marvel',
    'Existing custom display name',
    'Existing description',
    'relative'
)
`)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ensureRealityContinuity(
		context.Background(), db, reality,
	)

	if err != nil {
		t.Fatal(err)
	}

	var name string

	err = db.QueryRow(`
SELECT name
FROM universe_continuities
WHERE id = 'marvel-earth-616'
`).Scan(&name)

	if err != nil ||
		name != "Existing custom display name" {
		t.Fatalf("continuity changed: %s %v", name, err)
	}
}

func TestAutomaticRealityCreatesContinuity(t *testing.T) {
	db := automaticPlacementDatabase(t)
	_, reality := automaticPlacementFixture()

	reality.Designation = "Earth-12345"

	id, err := ensureRealityContinuity(
		context.Background(), db, reality,
	)

	if err != nil || id != "marvel-earth-12345" {
		t.Fatalf("continuity not created: %s %v", id, err)
	}
}

func TestAutomaticRealityDuplicateDetected(t *testing.T) {
	db := automaticPlacementDatabase(t)
	identity, _ := automaticPlacementFixture()

	_, err := db.Exec(`
INSERT INTO chronology_placements
VALUES (
    'marvel-earth-616',
    'X-Men',
    '0141',
    'Marvel',
    'issue',
    1963,
    1981
)
`)

	if err != nil {
		t.Fatal(err)
	}

	found, err := existingRealityPlacement(
		context.Background(),
		db,
		"marvel-earth-616",
		identity,
	)

	if err != nil || !found {
		t.Fatalf("duplicate not identified: %v %v",
			found, err)
	}
}

func TestAutomaticRealityDifferentRunNotDuplicate(t *testing.T) {
	db := automaticPlacementDatabase(t)
	identity, _ := automaticPlacementFixture()

	_, err := db.Exec(`
INSERT INTO chronology_placements
VALUES (
    'marvel-earth-616',
    'The X-Men',
    '141',
    'Marvel',
    'issue',
    2011,
    1981
)
`)

	if err != nil {
		t.Fatal(err)
	}

	found, err := existingRealityPlacement(
		context.Background(),
		db,
		"marvel-earth-616",
		identity,
	)

	if err != nil || found {
		t.Fatalf("different run treated as duplicate")
	}
}

func TestAutomaticRealityExistingImportSkipped(t *testing.T) {
	db := automaticPlacementDatabase(t)
	identity, _ := automaticPlacementFixture()

	_, err := db.Exec(`
INSERT INTO chronology_placements
VALUES (
    'marvel-earth-616',
    'The X-Men',
    '141',
    'Marvel',
    'issue',
    1963,
    1981
)
`)

	if err != nil {
		t.Fatal(err)
	}

	result, err := ImportAutomaticRealityPlacements(
		context.Background(),
		db,
		"fixture",
		identity,
	)

	if err != nil ||
		result.Existing != 1 ||
		result.Added != 0 {
		t.Fatalf("existing placement not preserved: %+v %v",
			result, err)
	}
}
