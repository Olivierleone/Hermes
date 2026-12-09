package database

import (
	"database/sql"
	"errors"
	"testing"
)

// chronologyConnectionFixture creates synthetic documented
// placements for relationship persistence tests.
func chronologyConnectionFixture(
	t *testing.T,
) (*sql.DB, ChronologyConnection) {
	t.Helper()

	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
INSERT INTO chronology_sources (
    id, name, reference, source_kind
)
VALUES (
    'connection-fixture',
    'Synthetic test source',
    'fixture',
    'curated'
);

INSERT INTO chronology_placements (
    id,
    continuity_id,
    source_id,
    title,
    source_item_key
)
VALUES
    (
        'first-story',
        'star-wars-canon',
        'connection-fixture',
        'First synthetic story',
        'first'
    ),
    (
        'second-story',
        'star-wars-canon',
        'connection-fixture',
        'Second synthetic story',
        'second'
    ),
    (
        'alternate-story',
        'star-wars-legends',
        'connection-fixture',
        'Alternate synthetic story',
        'alternate'
    );
`)

	if err != nil {
		t.Fatal(err)
	}

	return db, ChronologyConnection{
		FromPlacementID: "first-story",
		ToPlacementID:   "second-story",
		Relationship:    "continues",
		SourceID:        "connection-fixture",
		SourceReference: "fixture-relationship",
		Confidence:      "supported",
	}
}

// TestChronologyConnectionsPersistence verifies repeated
// source imports retain one stable relationship.
func TestChronologyConnectionsPersistence(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	for i := 0; i < 2; i++ {
		if err := SaveChronologyConnections(
			db, []ChronologyConnection{input},
		); err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err := db.QueryRow(`
SELECT COUNT(*) FROM chronology_connections
`).Scan(&count)

	if err != nil || count != 1 {
		t.Fatalf("Unexpected relationship count: %d, %v", count, err)
	}
}

// TestChronologyConnectionsEvidence verifies relationships
// without source attribution are rejected.
func TestChronologyConnectionsEvidence(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	input.SourceReference = ""

	err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	)

	if !errors.Is(err, ErrInvalidChronologyConnection) {
		t.Fatal("Unsourced connection accepted")
	}
}

// TestChronologyConnectionsSelfLink verifies a placement
// cannot be connected to itself.
func TestChronologyConnectionsSelfLink(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	input.ToPlacementID = input.FromPlacementID

	err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	)

	if !errors.Is(err, ErrInvalidChronologyConnection) {
		t.Fatal("Self-referencing connection accepted")
	}
}

// TestChronologyConnectionsContinuity verifies ordinary
// sequential relationships cannot silently cross realities.
func TestChronologyConnectionsContinuity(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	input.ToPlacementID = "alternate-story"

	err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	)

	if !errors.Is(err, ErrInvalidChronologyConnection) {
		t.Fatal("Invalid cross-continuity sequence accepted")
	}

	input.Relationship = "alternate_universe"

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}
}

// TestChronologyConnectionsRollback verifies a failed
// relationship cannot leave a partially imported batch.
func TestChronologyConnectionsRollback(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	invalid := input
	invalid.ToPlacementID = "nonexistent-placement"

	err := SaveChronologyConnections(
		db,
		[]ChronologyConnection{
			input,
			invalid,
		},
	)

	if err == nil {
		t.Fatal("Invalid placement accepted")
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM chronology_connections
`).Scan(&count)

	if err != nil || count != 0 {
		t.Fatal("Failed batch left partial relationships")
	}
}

// TestChronologyConnectionsCascade verifies deleting
// a documented placement removes its relationships.
func TestChronologyConnectionsCascade(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}

	_, err := db.Exec(`
DELETE FROM chronology_placements
WHERE id = 'second-story'
`)

	if err != nil {
		t.Fatal(err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM chronology_connections
`).Scan(&count)

	if err != nil || count != 0 {
		t.Fatal("Deleted placement left orphaned relationships")
	}
}
