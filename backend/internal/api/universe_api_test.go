package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// TestUniverseEmptyAPI verifies that unclassified remains
// accessible even when the library contains no books.
func TestUniverseEmptyAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	response := libraryRequest(
		t, mux, "GET", "/api/universes",
		nil, 200,
	)

	var result []database.UniverseSummary

	if err := json.Unmarshal(
		response.Body.Bytes(), &result,
	); err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 ||
		result[0].ID != "unclassified" ||
		result[0].BookCount != 0 {
		t.Fatalf("Unexpected universes: %+v", result)
	}

	response = libraryRequest(
		t, mux, "GET",
		"/api/universes/unclassified/books",
		nil, 200,
	)

	var books database.UniverseBookResult

	if err := json.Unmarshal(
		response.Body.Bytes(), &books,
	); err != nil {
		t.Fatal(err)
	}

	if books.Books == nil ||
		len(books.Books) != 0 ||
		books.Total != 0 {
		t.Fatalf("Unexpected books: %+v", books)
	}
}

// TestUniverseUnclassifiedAPI verifies that imported books
// remain accessible before metadata classification.
func TestUniverseUnclassifiedAPI(t *testing.T) {
	mux := newLibraryTestServer(t)
	root := t.TempDir()

	configureTestLibrary(t, mux, root)

	for _, name := range []string{
		"Alpha.cbz",
		"Beta.cbz",
	} {
		if err := os.WriteFile(
			filepath.Join(root, name),
			[]byte("test archive"),
			0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	libraryRequest(
		t, mux, "POST",
		"/api/libraries/default/scan",
		nil, 200,
	)

	response := libraryRequest(
		t, mux, "GET",
		"/api/universes",
		nil, 200,
	)

	var universes []database.UniverseSummary

	if err := json.Unmarshal(
		response.Body.Bytes(), &universes,
	); err != nil {
		t.Fatal(err)
	}

	if len(universes) != 1 ||
		universes[0].BookCount != 2 ||
		universes[0].CoverBookID == "" {
		t.Fatalf("Unexpected universe summary: %+v", universes)
	}

	base := "/api/universes/unclassified/books"

	response = libraryRequest(
		t, mux, "GET",
		base+"?limit=1&offset=0",
		nil, 200,
	)

	var first database.UniverseBookResult

	if err := json.Unmarshal(
		response.Body.Bytes(), &first,
	); err != nil {
		t.Fatal(err)
	}

	if first.Total != 2 ||
		len(first.Books) != 1 ||
		first.Books[0].MembershipSource != "unclassified" {
		t.Fatalf("Unexpected first page: %+v", first)
	}

	response = libraryRequest(
		t, mux, "GET",
		base+"?limit=1&offset=1",
		nil, 200,
	)

	var second database.UniverseBookResult

	if err := json.Unmarshal(
		response.Body.Bytes(), &second,
	); err != nil {
		t.Fatal(err)
	}

	if len(second.Books) != 1 ||
		second.Books[0].ID == first.Books[0].ID {
		t.Fatal("Universe pagination returned duplicate books")
	}

	response = libraryRequest(
		t, mux, "GET",
		base+"?search=Alpha",
		nil, 200,
	)

	var filtered database.UniverseBookResult

	if err := json.Unmarshal(
		response.Body.Bytes(), &filtered,
	); err != nil {
		t.Fatal(err)
	}

	if filtered.Total != 1 ||
		len(filtered.Books) != 1 {
		t.Fatalf("Unexpected filtered books: %+v", filtered)
	}
}

// TestUniverseInvalidInputAPI verifies unknown universe
// handling and bounded pagination parameters.
func TestUniverseInvalidInputAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	libraryRequest(
		t, mux, "GET",
		"/api/universes/unknown/books",
		nil, 404,
	)

	libraryRequest(
		t, mux, "GET",
		"/api/universes/marvel/books",
		nil, 200,
	)

	for _, query := range []string{
		"?limit=0",
		"?limit=201",
		"?limit=invalid",
		"?offset=-1",
		"?offset=invalid",
	} {
		libraryRequest(
			t, mux, "GET",
			"/api/universes/unclassified/books"+query,
			nil, 400,
		)
	}
}
