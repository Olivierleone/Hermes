package api

import "testing"

// TestReaderRevokedLibrary verifies existing book records
// cannot bypass revoked filesystem permissions.
func TestReaderRevokedLibrary(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	paths := []string{
		"/api/books/" + book.ID,
		"/api/books/" + book.ID + "/page/1",
	}

	for _, path := range paths {
		response := libraryRequest(
			t, mux, "GET", path, nil, 403,
		)

		if response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("Unauthorized reader response is cacheable")
		}
	}
}

// TestReaderUnconfiguredRoots ensures reader access
// fails closed when no library roots are permitted.
func TestReaderUnconfiguredRoots(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	t.Setenv("HERMES_ALLOWED_ROOTS", "")

	libraryRequest(
		t, mux, "GET",
		"/api/books/"+book.ID+"/page/1",
		nil, 403,
	)
}

// TestReaderInvalidPage verifies page number validation
// happens before opening any source archive.
func TestReaderInvalidPage(t *testing.T) {
	mux, _, book := newCoverStatusTestServer(t)

	for _, page := range []string{
		"0", "-1", "invalid",
	} {
		libraryRequest(
			t, mux, "GET",
			"/api/books/"+book.ID+"/page/"+page,
			nil, 400,
		)
	}
}
