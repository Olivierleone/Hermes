package database

import (
	"database/sql"
	"errors"
	"testing"
)

// TestChronologyAnchorPage verifies exact destination
// navigation even when the story is on another page.
func TestChronologyAnchorPage(t *testing.T) {
	db, _ := chronologyConnectionFixture(t)

	result, err := GetAnchoredChronology(
		db, "star-wars-canon", 1, 0, "second-story",
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Offset != 1 ||
		len(result.Nodes) != 1 ||
		result.Nodes[0].ID != "second-story" {
		t.Fatalf("Incorrect anchor page: %+v", result)
	}
}

// TestChronologyAnchorIsolation prevents anchors from
// resolving placements inside the wrong continuity.
func TestChronologyAnchorIsolation(t *testing.T) {
	db, _ := chronologyConnectionFixture(t)

	_, err := GetAnchoredChronology(
		db, "star-wars-canon", 48, 0, "alternate-story",
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Unexpected anchor result: %v", err)
	}
}

// TestChronologyAnchorMissing rejects unknown placements.
func TestChronologyAnchorMissing(t *testing.T) {
	db, _ := chronologyConnectionFixture(t)

	_, err := GetAnchoredChronology(
		db, "star-wars-canon", 48, 0, "nonexistent",
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Unexpected anchor result: %v", err)
	}
}

// TestChronologyAnchorBranch verifies expanded realities
// retain their documented connections to the origin.
func TestChronologyAnchorBranch(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	input.ToPlacementID = "alternate-story"
	input.Relationship = "alternate_universe"

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}

	result, err := GetAnchoredChronology(
		db, "star-wars-legends", 48, 0, "alternate-story",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Nodes) != 1 ||
		result.Nodes[0].ID != "alternate-story" ||
		len(result.Branches) != 1 ||
		result.Branches[0].TargetPlacementID != "first-story" {
		t.Fatalf("Expanded branch lost its origin: %+v", result)
	}
}
