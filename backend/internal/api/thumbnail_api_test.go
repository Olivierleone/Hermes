package api

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/thumbnail"
)

// TestCachedCoverDelivery verifies that existing artwork
// is served directly from the disk cache.
func TestCachedCoverDelivery(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	path := thumbnail.CoverPath(
		book.ID, book.Modified, book.Size,
	)

	if err := os.MkdirAll(
		filepath.Dir(path), 0755,
	); err != nil {
		t.Fatal(err)
	}

	content := []byte("cached artwork")

	if err := os.WriteFile(
		path, content, 0600,
	); err != nil {
		t.Fatal(err)
	}

	response := libraryRequest(
		t, mux, "GET",
		"/api/books/"+book.ID+"/cover",
		nil, 200,
	)

	if response.Header().Get("X-Hermes-Cache") != "HIT" {
		t.Fatal("expected cache hit")
	}

	if response.Body.String() != string(content) {
		t.Fatal("cached artwork changed")
	}
}

// TestMissingCoverDelivery verifies missing artwork
// returns immediately without synchronous generation.
func TestMissingCoverDelivery(t *testing.T) {
	mux, db, book := newCoverStatusTestServer(t)

	response := libraryRequest(
		t, mux, "GET",
		"/api/books/"+book.ID+"/cover",
		nil, 404,
	)

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing cover response is cacheable")
	}

	if response.Header().Get("X-Hermes-Cache") != "MISS" {
		t.Fatal("expected cache miss")
	}

	var count int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM cover_jobs",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("image request modified the generation queue")
	}
}

// TestCoverDeliveryDoesNotWait verifies that HTTP image
// requests do not wait for active generation locks.
func TestCoverDeliveryDoesNotWait(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	path := thumbnail.CoverPath(
		book.ID, book.Modified, book.Size,
	)

	release := thumbnail.CoverLocks.Acquire(path)
	defer release()

	done := make(chan int, 1)

	go func() {
		request := httptest.NewRequest(
			"GET",
			"/api/books/"+book.ID+"/cover",
			nil,
		)

		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)

		done <- response.Code
	}()

	select {
	case status := <-done:
		if status != 404 {
			t.Fatalf("unexpected status: %d", status)
		}
	case <-time.After(2 * time.Second):
		release()
		<-done
		t.Fatal("cover request blocked on generation lock")
	}
}

// TestUnauthorizedCoverDelivery verifies revoked library
// permissions prevent delivery of existing cached artwork.
func TestUnauthorizedCoverDelivery(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	path := thumbnail.CoverPath(
		book.ID, book.Modified, book.Size,
	)

	if err := os.MkdirAll(
		filepath.Dir(path), 0755,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		path, []byte("cached artwork"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	response := libraryRequest(
		t, mux, "GET",
		"/api/books/"+book.ID+"/cover",
		nil, 403,
	)

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("unauthorized response is cacheable")
	}
}
