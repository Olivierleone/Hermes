package database

import "testing"

// TestAutomaticSeriesOrderYears verifies natural issue
// ordering, publication years and reading recommendations.
func TestAutomaticSeriesOrderYears(t *testing.T) {
	firstYear := 2011
	secondYear := 2012
	lastYear := 2013

	group := automaticSeriesGroup{
		ID:        "example-run",
		Name:      "Example Series",
		Publisher: "DC",
		Books: []SeriesBook{
			{
				BookRecord: BookRecord{
					ID: "c", Title: "Issue 10",
				},
				Number:     "10",
				NumberKind: "issue",
				Year:       &lastYear,
			},
			{
				BookRecord: BookRecord{
					ID: "a", Title: "Issue 1",
					Completed: true,
				},
				Number:     "1",
				NumberKind: "issue",
				Year:       &firstYear,
			},
			{
				BookRecord: BookRecord{
					ID: "b", Title: "Issue 2",
				},
				Number:     "2",
				NumberKind: "issue",
				Year:       &secondYear,
			},
		},
	}

	plan := buildAutomaticSeriesOrder(
		group,
		map[string][]string{"a": {"dc"}},
	)

	if len(plan.Entries) != 3 ||
		plan.Entries[0].BookID != "a" ||
		plan.Entries[1].BookID != "b" ||
		plan.Entries[2].BookID != "c" {
		t.Fatalf("Invalid issue order: %+v", plan)
	}

	if plan.StartYear == nil ||
		*plan.StartYear != 2011 ||
		plan.EndYear == nil ||
		*plan.EndYear != 2013 {
		t.Fatalf("Invalid publication range: %+v", plan)
	}

	if plan.NextBookID != "b" ||
		plan.CompletedCount != 1 ||
		plan.DateBasis != "publication" {
		t.Fatalf("Invalid recommendation: %+v", plan)
	}

	if !matchesAutomaticUniverse(plan, "dc") ||
		matchesAutomaticUniverse(plan, "marvel") {
		t.Fatal("Invalid universe filtering")
	}
}

// TestAutomaticSeriesOrderDuplicate verifies that
// duplicate issue positions do not produce recommendations.
func TestAutomaticSeriesOrderDuplicate(t *testing.T) {
	group := automaticSeriesGroup{
		ID:   "duplicate-run",
		Name: "Example",
		Books: []SeriesBook{
			{
				BookRecord: BookRecord{ID: "a"},
				Number:     "01",
				NumberKind: "issue",
			},
			{
				BookRecord: BookRecord{ID: "b"},
				Number:     "1",
				NumberKind: "issue",
			},
		},
	}

	plan := buildAutomaticSeriesOrder(group, nil)

	if plan.Status != "conflicting" ||
		plan.NextBookID != "" {
		t.Fatalf("Unsafe recommendation: %+v", plan)
	}
}

// TestAutomaticSeriesOrderUnknownYear verifies that
// missing dates are not replaced with invented years.
func TestAutomaticSeriesOrderUnknownYear(t *testing.T) {
	group := automaticSeriesGroup{
		ID: "unknown-date",
		Books: []SeriesBook{
			{
				BookRecord: BookRecord{ID: "a"},
				Number:     "1",
				NumberKind: "issue",
			},
		},
	}

	plan := buildAutomaticSeriesOrder(group, nil)

	if plan.StartYear != nil ||
		plan.EndYear != nil ||
		plan.Entries[0].PublicationYear != nil {
		t.Fatalf("Invented publication year: %+v", plan)
	}
}

// TestAutomaticSeriesOrderRunIsolation verifies that
// separate runs cannot share generated timeline identities.
func TestAutomaticSeriesOrderRunIsolation(t *testing.T) {
	a := buildAutomaticSeriesOrder(
		automaticSeriesGroup{
			ID:   "2011-run",
			Name: "Batman",
		},
		nil,
	)

	b := buildAutomaticSeriesOrder(
		automaticSeriesGroup{
			ID:   "2016-run",
			Name: "Batman",
		},
		nil,
	)

	if a.ID == b.ID {
		t.Fatal("Separate series runs share an identity")
	}
}

// TestAutomaticSeriesOrderEmptyDiscovery verifies the
// automatic series query against an empty database.
func TestAutomaticSeriesOrderEmptyDiscovery(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	plans, err := DiscoverAutomaticSeriesOrders(db, "")

	if err != nil {
		t.Fatal(err)
	}

	if plans == nil || len(plans) != 0 {
		t.Fatalf("Unexpected series plans: %+v", plans)
	}
}
