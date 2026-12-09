package database

import "testing"

// TestLocalReadingOrderGaps verifies natural ordering
// and missing positions from explicit embedded counts.
func TestLocalReadingOrderGaps(t *testing.T) {
	groups := make(map[string]*localReadingOrderGroup)
	count := 4

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"alternate_series", "004", "book4", "Issue Four", &count,
	)

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"alternate_series", "001", "book1", "Issue One", &count,
	)

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"alternate_series", "002", "book2", "Issue Two", &count,
	)

	for _, group := range groups {
		finalizeLocalReadingOrder(group)
		order := group.order

		if order.Conflicting {
			t.Fatal("unexpected numbering conflict")
		}

		if len(order.Entries) != 3 ||
			order.Entries[0].BookID != "book1" ||
			order.Entries[2].BookID != "book4" {
			t.Fatalf("incorrect reading order: %+v", order)
		}

		if len(order.MissingPositions) != 1 ||
			order.MissingPositions[0] != 3 {
			t.Fatalf("incorrect missing positions: %+v", order)
		}
	}
}

// TestLocalReadingOrderConflicts verifies conflicting
// numbering cannot produce misleading missing positions.
func TestLocalReadingOrderConflicts(t *testing.T) {
	groups := make(map[string]*localReadingOrderGroup)
	count := 5

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"alternate_series", "001", "book1", "First", &count,
	)

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"alternate_series", "1", "book2", "Second", &count,
	)

	for _, group := range groups {
		finalizeLocalReadingOrder(group)

		if !group.order.Conflicting {
			t.Fatal("duplicate position was not detected")
		}

		if len(group.order.MissingPositions) != 0 {
			t.Fatal("conflicting order produced missing positions")
		}
	}
}

// TestLocalReadingOrderCountConflict verifies inconsistent
// expected counts remain unresolved.
func TestLocalReadingOrderCountConflict(t *testing.T) {
	groups := make(map[string]*localReadingOrderGroup)
	countA, countB := 5, 10

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"alternate_series", "1", "book1", "First", &countA,
	)

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"alternate_series", "2", "book2", "Second", &countB,
	)

	for _, group := range groups {
		finalizeLocalReadingOrder(group)

		if !group.order.Conflicting ||
			group.order.ExpectedCount != nil {
			t.Fatal("inconsistent counts were accepted")
		}
	}
}

// TestLocalReadingOrderPublisherIsolation verifies
// identically named events from different publishers
// cannot accidentally become one reading order.
func TestLocalReadingOrderPublisherIsolation(t *testing.T) {
	groups := make(map[string]*localReadingOrderGroup)

	addLocalReadingOrderHint(
		groups, "Origins", "Marvel",
		"story_arc", "1", "marvel1", "Marvel Issue", nil,
	)

	addLocalReadingOrderHint(
		groups, "Origins", "DC",
		"story_arc", "1", "dc1", "DC Issue", nil,
	)

	if len(groups) != 2 {
		t.Fatal("different publishers were incorrectly merged")
	}
}

// TestLocalReadingOrderUnknownCount verifies Hermes
// does not invent missing entries without expected counts.
func TestLocalReadingOrderUnknownCount(t *testing.T) {
	groups := make(map[string]*localReadingOrderGroup)

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"story_arc", "1", "book1", "First", nil,
	)

	addLocalReadingOrderHint(
		groups, "Example Event", "Marvel",
		"story_arc", "5", "book5", "Fifth", nil,
	)

	for _, group := range groups {
		finalizeLocalReadingOrder(group)

		if len(group.order.MissingPositions) != 0 {
			t.Fatal("missing positions were invented")
		}
	}
}
