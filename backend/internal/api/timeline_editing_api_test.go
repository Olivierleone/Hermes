package api

import (
	"testing"

	"hermes/internal/database"
)

// TestTimelineEntryEditingAPI verifies that editing an entry
// preserves its identity, position and relationships.
func TestTimelineEntryEditingAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	id := createTestTimeline(t, mux, "Editing test")
	a := createTestTimelineEntry(t, mux, id, "Issue A", false)
	b := createTestTimelineEntry(t, mux, id, "Issue B", false)

	base := "/api/timelines/" + id

	connection := timelineTestID(t, libraryRequest(
		t, mux, "POST", base+"/connections",
		database.TimelineConnectionInput{
			FromEntryID:  a,
			ToEntryID:    b,
			Relationship: "continues",
			Provenance:   "manual",
		}, 201,
	))

	year := 2015

	input := database.TimelineEntryInput{
		Title:           "Updated Issue A",
		SeriesName:      "Test Series",
		IssueNumber:     "1",
		Publisher:       "Marvel",
		PublicationYear: &year,
		Notes:           "Updated reading notes",
		Optional:        true,
	}

	libraryRequest(
		t, mux, "PUT", base+"/entries/"+a,
		input, 204,
	)

	detail := readTestTimeline(t, mux, id)
	entry := detail.Entries[0]

	if entry.ID != a ||
		entry.Position != 0 ||
		entry.Title != input.Title ||
		entry.SeriesName != input.SeriesName ||
		entry.IssueNumber != input.IssueNumber ||
		entry.Publisher != input.Publisher ||
		entry.PublicationYear == nil ||
		*entry.PublicationYear != year ||
		entry.Notes != input.Notes ||
		!entry.Optional ||
		!entry.Missing {
		t.Fatalf("Incorrect edited entry: %+v", entry)
	}

	if len(detail.Connections) != 1 ||
		detail.Connections[0].ID != connection ||
		detail.Connections[0].FromEntryID != a ||
		detail.Connections[0].ToEntryID != b {
		t.Fatal("Editing changed existing relationships")
	}

	if detail.NextEntryID != b {
		t.Fatal("Optional entry incorrectly blocks reading order")
	}

	// Reject references to unavailable books.
	unknown := "nonexistent-book"
	input.BookID = &unknown

	libraryRequest(
		t, mux, "PUT", base+"/entries/"+a,
		input, 404,
	)

	detail = readTestTimeline(t, mux, id)

	if detail.Entries[0].BookID != nil ||
		detail.Entries[0].Title != "Updated Issue A" {
		t.Fatal("Failed relinking modified the entry")
	}

	// Reject edits targeting another timeline.
	other := createTestTimeline(t, mux, "Other timeline")
	input.BookID = nil

	libraryRequest(
		t, mux, "PUT",
		"/api/timelines/"+other+"/entries/"+a,
		input, 404,
	)
}

// TestTimelineReorderAPI verifies atomic reordering,
// stable identifiers and stale-request rejection.
func TestTimelineReorderAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	id := createTestTimeline(t, mux, "Reorder test")
	a := createTestTimelineEntry(t, mux, id, "Issue A", false)
	b := createTestTimelineEntry(t, mux, id, "Issue B", false)
	c := createTestTimelineEntry(t, mux, id, "Issue C", false)

	base := "/api/timelines/" + id
	path := base + "/order"

	connection := timelineTestID(t, libraryRequest(
		t, mux, "POST", base+"/connections",
		database.TimelineConnectionInput{
			FromEntryID:  a,
			ToEntryID:    b,
			Relationship: "continues",
			Provenance:   "manual",
		}, 201,
	))

	input := database.TimelineReorderInput{
		ExpectedEntryIDs: []string{a, b, c},
		EntryIDs:         []string{c, a, b},
	}

	libraryRequest(t, mux, "PUT", path, input, 204)

	detail := readTestTimeline(t, mux, id)

	for position, expected := range input.EntryIDs {
		if detail.Entries[position].ID != expected ||
			detail.Entries[position].Position != position {
			t.Fatal("Reading order was not persisted correctly")
		}
	}

	if detail.NextEntryID != c {
		t.Fatal("Next entry was not updated")
	}

	if len(detail.Connections) != 1 ||
		detail.Connections[0].ID != connection ||
		detail.Connections[0].FromEntryID != a ||
		detail.Connections[0].ToEntryID != b {
		t.Fatal("Reordering modified relationships")
	}

	// Replaying a request with an outdated original order fails.
	libraryRequest(t, mux, "PUT", path, input, 409)

	// Duplicate identifiers are invalid.
	libraryRequest(t, mux, "PUT", path,
		database.TimelineReorderInput{
			ExpectedEntryIDs: []string{c, a, b},
			EntryIDs:         []string{c, a, a},
		}, 400,
	)

	// Incomplete permutations cannot remove entries.
	libraryRequest(t, mux, "PUT", path,
		database.TimelineReorderInput{
			ExpectedEntryIDs: []string{c, a, b},
			EntryIDs:         []string{c, a},
		}, 400,
	)

	// A valid but incomplete original snapshot is stale.
	libraryRequest(t, mux, "PUT", path,
		database.TimelineReorderInput{
			ExpectedEntryIDs: []string{c, a},
			EntryIDs:         []string{a, c},
		}, 409,
	)

	other := createTestTimeline(t, mux, "Other timeline")
	foreign := createTestTimelineEntry(
		t, mux, other, "Foreign issue", false,
	)

	libraryRequest(t, mux, "PUT", path,
		database.TimelineReorderInput{
			ExpectedEntryIDs: []string{c, a, b},
			EntryIDs:         []string{c, a, foreign},
		}, 400,
	)

	// Invalid requests must leave the stored order untouched.
	detail = readTestTimeline(t, mux, id)

	if detail.EntryCount != 3 ||
		detail.Entries[0].ID != c ||
		detail.Entries[1].ID != a ||
		detail.Entries[2].ID != b {
		t.Fatal("Invalid request modified the timeline")
	}

	// An unchanged order is safe to submit.
	libraryRequest(t, mux, "PUT", path,
		database.TimelineReorderInput{
			ExpectedEntryIDs: []string{c, a, b},
			EntryIDs:         []string{c, a, b},
		}, 204,
	)
}

// TestTimelineEmptyReorderAPI verifies empty timeline handling.
func TestTimelineEmptyReorderAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	id := createTestTimeline(t, mux, "Empty timeline")
	path := "/api/timelines/" + id + "/order"

	libraryRequest(t, mux, "PUT", path,
		database.TimelineReorderInput{
			ExpectedEntryIDs: []string{},
			EntryIDs:         []string{},
		}, 204,
	)

	libraryRequest(t, mux, "PUT", path,
		database.TimelineReorderInput{}, 400,
	)
}
