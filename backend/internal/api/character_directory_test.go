package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

func TestCharacterDirectorySearch(t *testing.T) {
	db, err := database.Open(filepath.Join(
		t.TempDir(), "directory.sqlite",
	))

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	_, err = db.Exec(`
        INSERT INTO books (
            id,title,path,relative_path,
            format,size,modified,page_count
        ) VALUES (
            'a','Comic A','a.cbz','a.cbz',
            'cbz',100,200,45
        )
    `)

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	_, err = database.SaveMetronIssueCharacters(
		ctx, db, "a", 73959, 200, 100,
		[]database.CharacterImport{
			{
				ExternalID: 145,
				Name:       "Spider-Man",
			},
			{
				ExternalID: 595,
				Name:       "Aunt May",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := loadDirectoryCandidates(
		ctx, db, "spider", 0,
	)

	if err != nil ||
		len(result) != 1 ||
		result[0].Name != "Spider-Man" {
		t.Fatalf("unexpected search: %+v %v", result, err)
	}

	result, err = loadDirectoryCandidates(
		ctx, db, "%", 0,
	)

	if err != nil || len(result) != 0 {
		t.Fatal("search wildcard not escaped")
	}

	result, err = loadDirectoryCandidates(
		ctx, db, "_", 0,
	)

	if err != nil || len(result) != 0 {
		t.Fatal("search underscore not escaped")
	}

	result, err = loadDirectoryCandidates(
		ctx, db, "", 0,
	)

	if err != nil || len(result) != 2 {
		t.Fatal("directory candidates missing")
	}

	next := result[0].ID

	result, err = loadDirectoryCandidates(
		ctx, db, "", next,
	)

	if err != nil ||
		len(result) != 1 ||
		result[0].ID <= next {
		t.Fatal("invalid directory cursor")
	}

	t.Log("Character search and cursor validation passed.")
}

func TestCharacterDirectoryRoutes(t *testing.T) {
	db, err := database.Open(filepath.Join(
		t.TempDir(), "routes.sqlite",
	))

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	handler := New(db)
	mux := http.NewServeMux()

	handler.registerPrivate(mux)

	routes := map[string]string{
		"/api/characters":         "GET /api/characters",
		"/api/characters/1/books": "GET /api/characters/{characterID}/books",
	}

	for path, expected := range routes {
		request := httptest.NewRequest(
			http.MethodGet, path, nil,
		)

		_, pattern := mux.Handler(request)

		if pattern != expected {
			t.Fatalf(
				"route mismatch: %s %s",
				path, pattern,
			)
		}
	}

	t.Log("Global character routes registered.")
}
