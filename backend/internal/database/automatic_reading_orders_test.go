package database

import "testing"

// TestAutomaticReadingOrderMissing verifies that an unknown
// required position blocks the next reading recommendation.
func TestAutomaticReadingOrderMissing(t *testing.T) {
	count := 4

	local := LocalReadingOrder{
		Name:          "Example event",
		Publisher:     "Marvel",
		Kind:          "alternate_series",
		ExpectedCount: &count,
		Entries: []LocalReadingOrderEntry{
			{BookID: "a", Title: "Comic A", Position: "1"},
			{BookID: "c", Title: "Comic C", Position: "3"},
			{BookID: "d", Title: "Comic D", Position: "4"},
		},
		MissingPositions: []int{2},
	}

	plan := buildAutomaticReadingOrder(
		local,
		map[string]bool{"a": true},
		map[string][]string{
			"a": {"marvel"},
			"c": {"marvel"},
			"d": {"marvel"},
		},
	)

	if len(plan.Entries) != 4 ||
		plan.CompletedCount != 1 ||
		plan.MissingCount != 1 ||
		!plan.NextMissing ||
		plan.NextPosition != "2" ||
		plan.NextBookID != "" {
		t.Fatalf("Unexpected plan: %+v", plan)
	}

	missing := plan.Entries[1]

	if !missing.Missing || missing.BookID != "" {
		t.Fatalf("Invalid missing entry: %+v", missing)
	}

	if len(plan.UniverseIDs) != 1 ||
		plan.UniverseIDs[0] != "marvel" {
		t.Fatalf("Unexpected universes: %v", plan.UniverseIDs)
	}
}

// TestAutomaticReadingOrderAcquisition verifies that a newly
// acquired issue can fill a known missing reading position.
func TestAutomaticReadingOrderAcquisition(t *testing.T) {
	local := LocalReadingOrder{
		Name:      "Example event",
		Publisher: "Marvel",
		Kind:      "story_arc",
		Entries: []LocalReadingOrderEntry{
			{BookID: "a", Title: "Comic A", Position: "1"},
			{BookID: "c", Title: "Comic C", Position: "3"},
		},
		MissingPositions: []int{2},
	}

	completed := map[string]bool{"a": true}

	before := buildAutomaticReadingOrder(
		local, completed, nil,
	)

	local.Entries = append(
		local.Entries,
		LocalReadingOrderEntry{
			BookID:   "b",
			Title:    "Comic B",
			Position: "2",
		},
	)

	local.MissingPositions = nil

	after := buildAutomaticReadingOrder(
		local, completed, nil,
	)

	if before.ID != after.ID {
		t.Fatal("Reading order identity changed")
	}

	if after.NextBookID != "b" ||
		after.NextPosition != "2" ||
		after.NextMissing ||
		after.MissingCount != 0 ||
		after.CompletedCount != 1 {
		t.Fatalf("Unexpected updated plan: %+v", after)
	}
}

// TestAutomaticReadingOrderConflict verifies that conflicting
// metadata cannot produce a confident next-book recommendation.
func TestAutomaticReadingOrderConflict(t *testing.T) {
	local := LocalReadingOrder{
		Name:        "Conflicting event",
		Kind:        "story_arc",
		Conflicting: true,
		Entries: []LocalReadingOrderEntry{
			{BookID: "a", Title: "Comic A", Position: "1"},
			{BookID: "b", Title: "Comic B", Position: "1"},
		},
	}

	plan := buildAutomaticReadingOrder(
		local, nil, nil,
	)

	if plan.Status != "conflicting" ||
		plan.NextBookID != "" ||
		plan.NextPosition != "" {
		t.Fatalf("Unexpected conflicting plan: %+v", plan)
	}
}

// TestAutomaticReadingOrderCompleted verifies that completed
// reading orders do not recommend another issue.
func TestAutomaticReadingOrderCompleted(t *testing.T) {
	local := LocalReadingOrder{
		Name: "Completed event",
		Kind: "story_arc",
		Entries: []LocalReadingOrderEntry{
			{BookID: "a", Title: "Comic A", Position: "1"},
			{BookID: "b", Title: "Comic B", Position: "2"},
		},
	}

	plan := buildAutomaticReadingOrder(
		local,
		map[string]bool{"a": true, "b": true},
		nil,
	)

	if plan.CompletedCount != 2 ||
		plan.NextBookID != "" ||
		plan.NextMissing {
		t.Fatalf("Unexpected completed plan: %+v", plan)
	}
}

// TestAutomaticReadingOrderCrossover verifies that plans
// retain membership in multiple fictional franchises.
func TestAutomaticReadingOrderCrossover(t *testing.T) {
	local := LocalReadingOrder{
		Name: "Crossover event",
		Kind: "alternate_series",
		Entries: []LocalReadingOrderEntry{
			{BookID: "a", Title: "Comic A", Position: "1"},
			{BookID: "b", Title: "Comic B", Position: "2"},
		},
	}

	plan := buildAutomaticReadingOrder(
		local,
		nil,
		map[string][]string{
			"a": {"transformers"},
			"b": {"gi-joe", "transformers"},
		},
	)

	if len(plan.UniverseIDs) != 2 ||
		plan.UniverseIDs[0] != "gi-joe" ||
		plan.UniverseIDs[1] != "transformers" {
		t.Fatalf("Unexpected crossover: %+v", plan)
	}
}

// TestAutomaticReadingOrderEmptyDiscovery verifies that
// discovery returns an empty array for an empty database.
func TestAutomaticReadingOrderEmptyDiscovery(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	plans, err := DiscoverAutomaticReadingOrders(db, "")

	if err != nil {
		t.Fatal(err)
	}

	if plans == nil || len(plans) != 0 {
		t.Fatalf("Unexpected plans: %+v", plans)
	}
}
