package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/coverqueue"
	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// newCoverStatusTestServer creates an isolated HTTP API
// containing one registered comic archive.
func newCoverStatusTestServer(
	t *testing.T,
) (*http.ServeMux, *sql.DB, database.BookRecord) {
	t.Helper()

	root := t.TempDir()

	t.Setenv("HERMES_ALLOWED_ROOTS", root)
	t.Setenv("HERMES_CACHE_DIR", t.TempDir())

	db, err := database.Open(
		filepath.Join(t.TempDir(), "api.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	mux := http.NewServeMux()
	New(db).registerPrivate(mux)

	configureTestLibrary(t, mux, root)

	if err := os.WriteFile(
		filepath.Join(root, "comic.cbz"),
		[]byte("test archive"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	libraryRequest(
		t, mux, "POST",
		"/api/libraries/default/scan",
		nil, 200,
	)

	result, err := database.ListBooks(
		db, "", "", 10, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Books) != 1 {
		t.Fatal("expected one test book")
	}

	return mux, db, result.Books[0]
}

// requestCoverState requests cover availability and verifies
// that temporary status responses cannot be browser-cached.
func requestCoverState(
	t *testing.T,
	mux *http.ServeMux,
	bookID string,
) string {
	t.Helper()

	response := libraryRequest(
		t, mux, "POST",
		"/api/books/"+bookID+"/cover/status",
		nil, 200,
	)

	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("cover status response is cacheable")
	}

	var state coverqueue.VisibleCoverState

	if err := json.Unmarshal(
		response.Body.Bytes(), &state,
	); err != nil {
		t.Fatal(err)
	}

	return state.Status
}

// TestCoverStatusPendingAPI verifies that missing artwork
// creates a high-priority persistent generation job.
func TestCoverStatusPendingAPI(t *testing.T) {
	mux, db, book := newCoverStatusTestServer(t)

	if state := requestCoverState(
		t, mux, book.ID,
	); state != "pending" {
		t.Fatalf("unexpected state: %s", state)
	}

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if job.BookID != book.ID ||
		job.Priority != coverqueue.VisiblePriority {
		t.Fatalf("unexpected queued job: %+v", job)
	}
}

// TestCoverStatusReadyAPI verifies existing cached artwork
// is immediately reported as available.
func TestCoverStatusReadyAPI(t *testing.T) {
	mux, db, book := newCoverStatusTestServer(t)

	path := thumbnail.CoverPath(
		book.ID, book.Modified, book.Size,
	)

	if err := os.MkdirAll(
		filepath.Dir(path), 0755,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		path, []byte("cached cover"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	if state := requestCoverState(
		t, mux, book.ID,
	); state != "ready" {
		t.Fatalf("unexpected state: %s", state)
	}

	var count int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM cover_jobs",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("cached cover created a generation job")
	}
}

// TestCoverStatusRunningAPI verifies an active generation
// task is reported without starting another attempt.
func TestCoverStatusRunningAPI(t *testing.T) {
	mux, db, book := newCoverStatusTestServer(t)

	requestCoverState(t, mux, book.ID)

	if _, err := database.ClaimCoverJob(db); err != nil {
		t.Fatal(err)
	}

	if state := requestCoverState(
		t, mux, book.ID,
	); state != "running" {
		t.Fatalf("unexpected state: %s", state)
	}
}

// TestCoverStatusFailedAPI verifies failed generation
// remains stable instead of retrying on every request.
func TestCoverStatusFailedAPI(t *testing.T) {
	mux, db, book := newCoverStatusTestServer(t)

	requestCoverState(t, mux, book.ID)

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if err := database.FailCoverJob(
		db, job.ID, job.Attempts, "invalid archive",
	); err != nil {
		t.Fatal(err)
	}

	if state := requestCoverState(
		t, mux, book.ID,
	); state != "failed" {
		t.Fatalf("unexpected state: %s", state)
	}
}

// TestCoverStatusUnauthorizedAPI verifies revoked library
// permissions prevent new cover generation requests.
func TestCoverStatusUnauthorizedAPI(t *testing.T) {
	mux, db, book := newCoverStatusTestServer(t)

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	libraryRequest(
		t, mux, "POST",
		"/api/books/"+book.ID+"/cover/status",
		nil, 403,
	)

	var count int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM cover_jobs",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("unauthorized request created a job")
	}
}

// TestCoverStatusUnknownBookAPI verifies nonexistent
// books return HTTP 404.
func TestCoverStatusUnknownBookAPI(t *testing.T) {
	mux, _, _ := newCoverStatusTestServer(t)

	libraryRequest(
		t, mux, "POST",
		"/api/books/unknown/cover/status",
		nil, 404,
	)
}

// TestCoverStatusMethodAPI verifies that a GET request
// cannot create or reprioritize a generation task.
func TestCoverStatusMethodAPI(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	libraryRequest(
		t, mux, "GET",
		"/api/books/"+book.ID+"/cover/status",
		nil, 405,
	)
}
