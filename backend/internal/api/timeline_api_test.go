package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hermes/internal/database"
)

// timelineTestID extracts the identifier from a creation response.
func timelineTestID(
	t *testing.T,
	response *httptest.ResponseRecorder,
) string {
	t.Helper()

	var result struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if result.ID == "" {
		t.Fatal("Missing created identifier")
	}

	return result.ID
}

// createTestTimeline creates an isolated custom reading timeline.
func createTestTimeline(
	t *testing.T,
	mux *http.ServeMux,
	name string,
) string {
	t.Helper()

	return timelineTestID(t, libraryRequest(
		t, mux, "POST", "/api/timelines",
		database.TimelineInput{
			Name: name,
			Kind: "custom",
		}, 201,
	))
}

// createTestTimelineEntry creates a missing issue placeholder.
func createTestTimelineEntry(
	t *testing.T,
	mux *http.ServeMux,
	timelineID, title string,
	optional bool,
) string {
	t.Helper()

	return timelineTestID(t, libraryRequest(
		t, mux, "POST",
		"/api/timelines/"+timelineID+"/entries",
		database.TimelineEntryInput{
			Title:    title,
			Optional: optional,
		}, 201,
	))
}

// readTestTimeline decodes the complete timeline detail response.
func readTestTimeline(
	t *testing.T,
	mux *http.ServeMux,
	timelineID string,
) database.TimelineDetail {
	t.Helper()

	response := libraryRequest(
		t, mux, "GET",
		"/api/timelines/"+timelineID, nil, 200,
	)

	var result database.TimelineDetail

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	return result
}

// TestTimelineCRUDAPI verifies timeline creation, editing and deletion.
func TestTimelineCRUDAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	response := libraryRequest(
		t, mux, "GET", "/api/timelines", nil, 200,
	)

	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatal("Expected an empty timeline array")
	}

	id := createTestTimeline(t, mux, "Secret Wars")
	path := "/api/timelines/" + id

	detail := readTestTimeline(t, mux, id)

	if detail.Name != "Secret Wars" ||
		detail.Source != "manual" ||
		detail.Entries == nil ||
		detail.Connections == nil {
		t.Fatalf("Unexpected timeline: %+v", detail)
	}

	libraryRequest(t, mux, "PUT", path,
		database.TimelineInput{
			Name:      "Secret Wars Reading Order",
			Publisher: "Marvel",
			Kind:      "crossover",
		}, 200,
	)

	detail = readTestTimeline(t, mux, id)

	if detail.Publisher != "Marvel" || detail.Kind != "crossover" {
		t.Fatal("Timeline update was not saved")
	}

	libraryRequest(t, mux, "DELETE", path, nil, 204)
	libraryRequest(t, mux, "GET", path, nil, 404)
	libraryRequest(t, mux, "DELETE", path, nil, 404)
}

// TestTimelineEntriesAPI verifies missing issues and required reading order.
func TestTimelineEntriesAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	id := createTestTimeline(t, mux, "Reading order")

	optional := createTestTimelineEntry(
		t, mux, id, "Optional tie-in", true,
	)

	required := createTestTimelineEntry(
		t, mux, id, "Required issue", false,
	)

	detail := readTestTimeline(t, mux, id)

	if detail.EntryCount != 2 ||
		detail.MissingCount != 2 ||
		detail.CompletedCount != 0 ||
		detail.NextEntryID != required {
		t.Fatalf("Incorrect reading order: %+v", detail)
	}

	if detail.Entries[0].ID != optional ||
		detail.Entries[1].ID != required ||
		!detail.Entries[1].Missing ||
		detail.Entries[1].Book != nil {
		t.Fatal("Incorrect entry order or availability")
	}

	unknownBook := "nonexistent-book"

	libraryRequest(t, mux, "POST",
		"/api/timelines/"+id+"/entries",
		database.TimelineEntryInput{
			BookID: &unknownBook,
		}, 404,
	)

	libraryRequest(t, mux, "DELETE",
		"/api/timelines/"+id+"/entries/"+optional,
		nil, 204,
	)

	detail = readTestTimeline(t, mux, id)

	if detail.EntryCount != 1 || detail.NextEntryID != required {
		t.Fatal("Entry deletion changed the required reading order")
	}
}

// TestTimelineConnectionsAPI verifies relationship isolation and cascading deletion.
func TestTimelineConnectionsAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	first := createTestTimeline(t, mux, "Universe A")
	second := createTestTimeline(t, mux, "Universe B")

	a := createTestTimelineEntry(t, mux, first, "Issue A", false)
	b := createTestTimelineEntry(t, mux, first, "Issue B", false)
	c := createTestTimelineEntry(t, mux, second, "Issue C", false)

	path := "/api/timelines/" + first + "/connections"

	input := database.TimelineConnectionInput{
		FromEntryID:  a,
		ToEntryID:    b,
		Relationship: "continues",
		Provenance:   "manual",
		Confirmed:    true,
	}

	connection := timelineTestID(t, libraryRequest(
		t, mux, "POST", path, input, 201,
	))

	libraryRequest(t, mux, "POST", path, input, 409)

	input.ToEntryID = c
	libraryRequest(t, mux, "POST", path, input, 400)

	input.ToEntryID = a
	libraryRequest(t, mux, "POST", path, input, 400)

	input.ToEntryID = b
	input.Provenance = "curated"
	input.SourceReference = "Unverified external claim"

	libraryRequest(t, mux, "POST", path, input, 400)

	detail := readTestTimeline(t, mux, first)

	if len(detail.Connections) != 1 ||
		detail.Connections[0].ID != connection ||
		detail.Connections[0].Provenance != "manual" {
		t.Fatal("Incorrect stored connections")
	}

	libraryRequest(t, mux, "DELETE",
		"/api/timelines/"+second+"/connections/"+connection,
		nil, 404,
	)

	libraryRequest(t, mux, "DELETE",
		"/api/timelines/"+second+"/entries/"+a,
		nil, 404,
	)

	libraryRequest(t, mux, "DELETE",
		"/api/timelines/"+first+"/entries/"+a,
		nil, 204,
	)

	detail = readTestTimeline(t, mux, first)

	if len(detail.Connections) != 0 || detail.EntryCount != 1 {
		t.Fatal("Entry deletion did not cascade to connections")
	}

	libraryRequest(t, mux, "DELETE",
		"/api/timelines/"+first,
		nil, 204,
	)

	if readTestTimeline(t, mux, second).EntryCount != 1 {
		t.Fatal("Deleting a timeline affected another timeline")
	}
}

// TestTimelineInvalidInputAPI verifies strict bounded JSON parsing.
func TestTimelineInvalidInputAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	cases := []struct {
		name   string
		body   string
		status int
	}{
		{"Malformed", `{invalid`, 400},
		{"Null", `null`, 400},
		{"Array", `[]`, 400},
		{"UnknownField", `{"name":"Test","kind":"custom","extra":1}`, 400},
		{"TrailingJSON", `{"name":"Test","kind":"custom"} {}`, 400},
		{"EmptyName", `{"name":"","kind":"custom"}`, 400},
		{"InvalidKind", `{"name":"Test","kind":"unknown"}`, 400},
		{"NullCharacter", `{"name":"Test\u0000","kind":"custom"}`, 400},
		{"Oversized", `{"name":"` + strings.Repeat("x", 140*1024) + `"}`, 413},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(
				"POST", "/api/timelines",
				strings.NewReader(tc.body),
			)

			request.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != tc.status {
				t.Fatalf("Expected %d, got %d: %s",
					tc.status, response.Code, response.Body.String())
			}
		})
	}

	libraryRequest(t, mux, "GET",
		"/api/timelines?limit=501", nil, 400)

	libraryRequest(t, mux, "GET",
		"/api/timelines?offset=-1", nil, 400)
}

// TestTimelineDiscoveryAPI verifies local discovery on a fresh database.
func TestTimelineDiscoveryAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	response := libraryRequest(
		t, mux, "GET", "/api/timelines/discover", nil, 200,
	)

	var result struct {
		StoryArcs     []database.StoryArcSuggestion `json:"storyArcs"`
		ReadingOrders []database.LocalReadingOrder  `json:"readingOrders"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if result.StoryArcs == nil ||
		result.ReadingOrders == nil ||
		len(result.StoryArcs) != 0 ||
		len(result.ReadingOrders) != 0 {
		t.Fatal("Expected empty discovery arrays")
	}
}
