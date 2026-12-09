package database

import "testing"

// TestChronologyBranchDiscovery verifies that a documented
// alternate reality is discoverable from either endpoint.
func TestChronologyBranchDiscovery(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	input.ToPlacementID = "alternate-story"
	input.Relationship = "alternate_universe"

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}

	graph, err := GetContinuityChronology(
		db, "star-wars-canon", 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(graph.Branches) != 1 ||
		len(graph.Connections) != 0 ||
		graph.BranchesTruncated {
		t.Fatalf("Unexpected graph: %+v", graph)
	}

	branch := graph.Branches[0]

	if branch.AnchorPlacementID != "first-story" ||
		branch.TargetPlacementID != "alternate-story" ||
		branch.TargetContinuityID != "star-wars-legends" ||
		branch.TargetCalendar != "bby_aby" ||
		branch.Incoming ||
		branch.Connection.SourceReference != input.SourceReference {
		t.Fatalf("Unexpected branch: %+v", branch)
	}

	if branch.TargetFictionalYear != nil {
		t.Fatal("Unknown fictional date was invented")
	}

	reverse, err := GetContinuityChronology(
		db, "star-wars-legends", 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(reverse.Branches) != 1 ||
		!reverse.Branches[0].Incoming ||
		reverse.Branches[0].TargetPlacementID != "first-story" {
		t.Fatalf("Invalid reverse branch: %+v", reverse)
	}
}

// TestChronologyBranchIsolation verifies ordinary story
// connections are not presented as alternate realities.
func TestChronologyBranchIsolation(t *testing.T) {
	db, input := chronologyConnectionFixture(t)

	if err := SaveChronologyConnections(
		db, []ChronologyConnection{input},
	); err != nil {
		t.Fatal(err)
	}

	graph, err := GetContinuityChronology(
		db, "star-wars-canon", 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if graph.Branches == nil ||
		len(graph.Branches) != 0 ||
		len(graph.Connections) != 1 {
		t.Fatalf("Invalid branch isolation: %+v", graph)
	}
}

// TestChronologyBranchEmpty verifies an empty page
// does not retrieve unrelated reality connections.
func TestChronologyBranchEmpty(t *testing.T) {
	db, _ := chronologyConnectionFixture(t)

	graph, err := GetContinuityChronology(
		db, "star-wars-canon", 48, 100,
	)

	if err != nil {
		t.Fatal(err)
	}

	if graph.Branches == nil ||
		len(graph.Branches) != 0 ||
		graph.BranchesTruncated {
		t.Fatal("Unexpected branches on empty page")
	}
}
