package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hermes/internal/offline"
)

func TestChronologySynopsisOptionalProvider(t *testing.T) {
	handler := &API{}
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/chronology/{id}/synopsis",
		handler.getChronologySynopsis,
	)

	request := httptest.NewRequest(
		"GET", "/api/chronology/example/synopsis", nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != 200 {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	var result offline.SynopsisResult

	if err := json.Unmarshal(
		response.Body.Bytes(), &result,
	); err != nil {
		t.Fatal(err)
	}

	if result.Status != "unavailable" ||
		result.Issue != nil {
		t.Fatalf("unexpected response: %+v", result)
	}

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing cache protection")
	}
}

func TestChronologySynopsisRejectsLongID(t *testing.T) {
	handler := &API{}
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/chronology/{id}/synopsis",
		handler.getChronologySynopsis,
	)

	request := httptest.NewRequest(
		"GET",
		"/api/chronology/"+strings.Repeat("x", 201)+"/synopsis",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != 400 {
		t.Fatalf("unexpected status: %d", response.Code)
	}
}
