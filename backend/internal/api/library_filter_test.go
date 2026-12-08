package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// TestLibraryBookFilteringAPI verifies that library selection
// is correctly passed from HTTP requests to database queries.
func TestLibraryBookFilteringAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	comicsRoot := t.TempDir()
	mangaRoot := t.TempDir()

	configureTestLibrary(t, mux, comicsRoot)

	response := libraryRequest(
		t, mux, "POST", "/api/libraries",
		libraryInput{
			Name:     "Manga",
			RootPath: mangaRoot,
			Type:     "manga",
		},
		201,
	)

	var manga database.Library

	if err := json.Unmarshal(
		response.Body.Bytes(), &manga,
	); err != nil {
		t.Fatal(err)
	}

	for _, root := range []string{comicsRoot, mangaRoot} {
		if err := os.WriteFile(
			filepath.Join(root, "SharedTitle.cbz"),
			[]byte("test archive"),
			0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	libraryRequest(
		t, mux, "POST",
		"/api/libraries/default/scan", nil, 200,
	)

	libraryRequest(
		t, mux, "POST",
		"/api/libraries/"+manga.ID+"/scan", nil, 200,
	)

	global := requestFilteredBooks(t, mux, "/api/books")

	if global.Total != 2 {
		t.Fatalf("Expected two global books: %+v", global)
	}

	comics := requestFilteredBooks(
		t, mux, "/api/books?libraryId=default",
	)

	mangaBooks := requestFilteredBooks(
		t, mux, "/api/books?libraryId="+manga.ID,
	)

	if comics.Total != 1 || len(comics.Books) != 1 ||
		mangaBooks.Total != 1 || len(mangaBooks.Books) != 1 {
		t.Fatal("Library filtering returned incorrect counts")
	}

	if comics.Books[0].ID == mangaBooks.Books[0].ID {
		t.Fatal("Separate libraries returned the same book")
	}

	filtered := requestFilteredBooks(
		t, mux,
		"/api/books?libraryId="+manga.ID+
			"&search=SharedTitle&format=cbz&status=unread",
	)

	if filtered.Total != 1 || len(filtered.Books) != 1 ||
		filtered.Books[0].ID != mangaBooks.Books[0].ID {
		t.Fatal("Combined library filters failed")
	}

	unknown := requestFilteredBooks(
		t, mux, "/api/books?libraryId=unknown",
	)

	if unknown.Total != 0 || len(unknown.Books) != 0 {
		t.Fatal("Unknown library returned unrelated books")
	}
}

// requestFilteredBooks retrieves and decodes a paginated
// book collection from the Hermes HTTP API.
func requestFilteredBooks(
	t *testing.T,
	mux *http.ServeMux,
	path string,
) database.LibraryResult {
	t.Helper()

	response := libraryRequest(
		t, mux, "GET", path, nil, 200,
	)

	var result database.LibraryResult

	if err := json.Unmarshal(
		response.Body.Bytes(), &result,
	); err != nil {
		t.Fatal(err)
	}

	return result
}
