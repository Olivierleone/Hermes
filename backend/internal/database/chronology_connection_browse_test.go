package database

import "testing"

// TestChronologyVisibleConnections verifies documented
// relationships are returned with their visible placements.
func TestChronologyVisibleConnections(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}

	result, err := GetContinuityChronology(
		db, "star-wars-canon", 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Nodes) != 2 ||
		len(result.Connections) != 1 {
		t.Fatalf("Unexpected chronology: %+v", result)
	}

	connection := result.Connections[0]

	if connection.FromPlacementID != input.FromPlacementID ||
		connection.ToPlacementID != input.ToPlacementID ||
		connection.SourceReference != input.SourceReference {
		t.Fatal("Relationship provenance or identity lost")
	}
}

// TestChronologyVisibleConnectionsPagination verifies
// connections never reference an undisplayed graph node.
func TestChronologyVisibleConnectionsPagination(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}

	result, err := GetContinuityChronology(
		db, "star-wars-canon", 1, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Nodes) != 1 ||
		len(result.Connections) != 0 {
		t.Fatal("Off-page relationship was returned")
	}
}

// TestChronologyVisibleConnectionsContinuity verifies
// other realities are not silently merged into the view.
func TestChronologyVisibleConnectionsContinuity(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	input.ToPlacementID = "alternate-story"
	input.Relationship = "alternate_universe"

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}

	result, err := GetContinuityChronology(
		db, "star-wars-canon", 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Connections) != 0 {
		t.Fatal("Other continuity leaked into graph")
	}
}

// TestChronologyVisibleConnectionsEmpty verifies empty
// relationship results serialize as arrays rather than null.
func TestChronologyVisibleConnectionsEmpty(t *testing.T) {
	db, _ := chronologyConnectionFixture(t)

	result, err := GetContinuityChronology(
		db, "star-wars-canon", 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Connections == nil ||
		len(result.Connections) != 0 {
		t.Fatal("Invalid empty relationship result")
	}
}
