package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"hermes/internal/activity"
)

func TestPrepareUnknownBook(t *testing.T) {
	mux, _, _ := newCoverStatusTestServer(t)

	response := libraryRequest(
		t, mux, "POST",
		"/api/books/unknown-book/prepare",
		nil, 404,
	)

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("Preparation response must not be cached")
	}
}

func TestPrepareSmallArchiveSkipped(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	response := libraryRequest(
		t, mux, "POST",
		"/api/books/"+book.ID+"/prepare",
		nil, 204,
	)

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("Preparation response must not be cached")
	}

	if response.Body.Len() != 0 {
		t.Fatal("Expected empty preparation response")
	}
}

func TestPrepareRejectsWrongMethod(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/books/"+book.ID+"/prepare",
		nil,
	)

	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"Expected HTTP 405, got %d",
			response.Code,
		)
	}
}

func TestPrepareCancelledRequest(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/books/"+book.ID+"/prepare",
		nil,
	)

	ctx, cancel := context.WithCancel(request.Context())
	cancel()

	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request.WithContext(ctx))

	if response.Body.Len() != 0 {
		t.Fatal("Cancelled preparation produced a response body")
	}
}

func TestPrepareSlotIsBounded(t *testing.T) {
	if cap(archivePrepareSlot) != 1 {
		t.Fatal("Preparation must have exactly one slot")
	}

	select {
	case archivePrepareSlot <- struct{}{}:
		defer func() { <-archivePrepareSlot }()
	default:
		t.Fatal("Preparation slot was not available")
	}

	select {
	case archivePrepareSlot <- struct{}{}:
		<-archivePrepareSlot
		t.Fatal("Multiple speculative preparations permitted")
	default:
	}
}

func TestPrepareReaderActivitySignal(t *testing.T) {
	tracker := &activity.ReaderTracker{}

	finish := tracker.Begin()

	if !tracker.Busy() {
		finish()
		t.Fatal("Active reading was not detected")
	}

	finish()

	if tracker.Active() != 0 {
		t.Fatal("Reader activity was not released")
	}
}
