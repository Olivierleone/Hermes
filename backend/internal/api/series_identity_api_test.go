package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"hermes/internal/database"
)

// TestSeriesIdentityAPILifecycle verifies confirmation,
// retrieval and reset through registered HTTP endpoints.
func TestSeriesIdentityAPILifecycle(t *testing.T) {
	mux := createSeriesAPIFixture(t)
	path := "/api/series/test-series/identity"

	request := func(method, body string, expected int) *httptest.ResponseRecorder {
		t.Helper()

		req := httptest.NewRequest(
			method, path, strings.NewReader(body),
		)
		req.Header.Set("Content-Type", "application/json")

		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)

		if response.Code != expected {
			t.Fatalf(
				"%s: expected %d, got %d: %s",
				method, expected, response.Code,
				response.Body.String(),
			)
		}

		return response
	}

	request("GET", "", 404)

	request("PUT", `{
        "publisher": "DC",
        "startYear": 2016,
        "evidence": "Confirmed fixture"
    }`, 204)

	response := request("GET", "", 200)

	var result database.SeriesIdentityOverride

	if err := json.Unmarshal(
		response.Body.Bytes(), &result,
	); err != nil {
		t.Fatal(err)
	}

	if result.SeriesID != "test-series" ||
		result.StartYear != 2016 ||
		result.Publisher != "DC" {
		t.Fatalf("Incorrect identity: %+v", result)
	}

	request("DELETE", "", 204)
	request("GET", "", 404)
}

// TestSeriesIdentityAPIValidation rejects invalid,
// mismatched and malformed confirmation requests.
func TestSeriesIdentityAPIValidation(t *testing.T) {
	mux := createSeriesAPIFixture(t)

	tests := []struct {
		name string
		body string
	}{
		{"Null", `null`},
		{"MissingYear", `{"evidence":"Test"}`},
		{"MissingEvidence", `{"startYear":2016}`},
		{"InvalidYear", `{"startYear":10000,"evidence":"Test"}`},
		{"UnknownField", `{"startYear":2016,"evidence":"Test","extra":true}`},
		{"WrongSeries", `{"seriesId":"different","startYear":2016,"evidence":"Test"}`},
		{"TrailingJSON", `{"startYear":2016,"evidence":"Test"} {}`},
		{"Oversized", `{"evidence":"` + strings.Repeat("x", 17000) + `"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(
				"PUT",
				"/api/series/test-series/identity",
				strings.NewReader(tc.body),
			)

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, req)

			if response.Code != 400 {
				t.Fatalf("Expected 400, got %d", response.Code)
			}
		})
	}
}

// TestSeriesIdentityAPIUnknownSeries prevents confirmation
// of a nonexistent series.
func TestSeriesIdentityAPIUnknownSeries(t *testing.T) {
	mux := createSeriesAPIFixture(t)

	req := httptest.NewRequest(
		"PUT",
		"/api/series/nonexistent/identity",
		strings.NewReader(
			`{"startYear":2016,"evidence":"Test"}`,
		),
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)

	if response.Code != 404 {
		t.Fatalf("Expected 404, got %d", response.Code)
	}
}
