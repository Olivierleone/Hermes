package api

import (
	"bytes"
	"encoding/json"
	"hermes/internal/database"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// newLibraryTestServer creates an isolated database and registers
// the Hermes HTTP API for integration testing.
func newLibraryTestServer(t *testing.T) *http.ServeMux {
	t.Setenv("HERMES_ALLOWED_ROOTS", os.TempDir())
	t.Helper()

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

	return mux
}

// libraryRequest sends a simulated HTTP request with an optional
// JSON body and verifies the expected response status.
func libraryRequest(
	t *testing.T,
	mux *http.ServeMux,
	method, path string,
	body any,
	expectedStatus int,
) *httptest.ResponseRecorder {
	t.Helper()

	var data []byte

	if body != nil {
		var err error

		data, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}

	request := httptest.NewRequest(
		method, path, bytes.NewReader(data),
	)

	request.Header.Set(
		"Content-Type", "application/json",
	)

	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != expectedStatus {
		t.Fatalf(
			"%s %s: expected %d, got %d: %s",
			method,
			path,
			expectedStatus,
			response.Code,
			response.Body.String(),
		)
	}

	return response
}

// configureTestLibrary registers the original Comics root.
func configureTestLibrary(
	t *testing.T,
	mux *http.ServeMux,
	root string,
) {
	t.Helper()

	libraryRequest(
		t, mux, "PUT", "/api/libraries/default",
		libraryInput{
			Name:     "Comics",
			RootPath: root,
			Type:     "comics",
		},
		200,
	)
}

// TestListLibrariesAPI verifies that a fresh database exposes
// its default Comics library.
func TestListLibrariesAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	response := libraryRequest(
		t, mux, "GET", "/api/libraries", nil, 200,
	)

	var libraries []database.Library

	if err := json.Unmarshal(
		response.Body.Bytes(), &libraries,
	); err != nil {
		t.Fatal(err)
	}

	if len(libraries) != 1 ||
		libraries[0].ID != database.DefaultLibraryID {
		t.Fatalf("Unexpected libraries: %+v", libraries)
	}
}

// TestGetLibraryAPI verifies retrieval by stable library ID.
func TestGetLibraryAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	libraryRequest(
		t, mux, "GET", "/api/libraries/default",
		nil, 200,
	)

	libraryRequest(
		t, mux, "GET", "/api/libraries/unknown",
		nil, 404,
	)
}

// TestConfigureLibraryAPI verifies initial configuration
// of the migrated Comics library.
func TestConfigureLibraryAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	configureTestLibrary(t, mux, t.TempDir())

	response := libraryRequest(
		t, mux, "GET", "/api/libraries/default",
		nil, 200,
	)

	var library database.Library

	if err := json.Unmarshal(
		response.Body.Bytes(), &library,
	); err != nil {
		t.Fatal(err)
	}

	if library.RootPath == "" || library.Name != "Comics" {
		t.Fatal("Library configuration was not saved")
	}
}

// TestCreateLibraryAPI verifies creation of an independent
// manga collection through the HTTP API.
func TestCreateLibraryAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	configureTestLibrary(t, mux, t.TempDir())

	response := libraryRequest(
		t, mux, "POST", "/api/libraries",
		libraryInput{
			Name:     "Manga",
			RootPath: t.TempDir(),
			Type:     "manga",
		},
		201,
	)

	var library database.Library

	if err := json.Unmarshal(
		response.Body.Bytes(), &library,
	); err != nil {
		t.Fatal(err)
	}

	if library.ID == "" ||
		library.ID == database.DefaultLibraryID ||
		library.Type != "manga" {
		t.Fatalf("Incorrect created library: %+v", library)
	}
}

// TestRejectOverlappingLibraryAPI verifies that duplicate
// roots cannot be registered through HTTP requests.
func TestRejectOverlappingLibraryAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	root := t.TempDir()

	configureTestLibrary(t, mux, root)

	libraryRequest(
		t, mux, "POST", "/api/libraries",
		libraryInput{
			Name:     "Duplicate",
			RootPath: root,
			Type:     "manga",
		},
		400,
	)
}

// TestInvalidLibraryInputAPI verifies malformed requests and
// unknown configuration fields are rejected.
func TestInvalidLibraryInputAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	libraryRequest(
		t, mux, "POST", "/api/libraries",
		map[string]string{
			"name":       "Invalid",
			"unexpected": "field",
		},
		400,
	)

	request := httptest.NewRequest(
		"POST",
		"/api/libraries",
		bytes.NewBufferString("{invalid"),
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != 400 {
		t.Fatal("Malformed JSON was accepted")
	}
}

// TestScanLibraryAPI verifies the complete HTTP scanning
// workflow using a temporary directory.
func TestScanLibraryAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	root := t.TempDir()

	configureTestLibrary(t, mux, root)

	if err := os.WriteFile(
		filepath.Join(root, "comic.cbz"),
		[]byte("test archive"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	response := libraryRequest(
		t, mux, "POST", "/api/libraries/default/scan",
		nil, 200,
	)

	var result database.LibraryScanResult

	if err := json.Unmarshal(
		response.Body.Bytes(), &result,
	); err != nil {
		t.Fatal(err)
	}

	if result.Added != 1 || result.Total != 1 {
		t.Fatalf("Unexpected scan result: %+v", result)
	}
}

// TestRejectEmptyScanAPI verifies that empty library scans
// are rejected through the public scanning endpoint.
func TestRejectEmptyScanAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	configureTestLibrary(t, mux, t.TempDir())

	libraryRequest(
		t, mux, "POST", "/api/libraries/default/scan",
		nil, 400,
	)
}

// TestUnknownLibraryScanAPI verifies that nonexistent libraries
// return HTTP 404 rather than initiating a scan.
func TestUnknownLibraryScanAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	libraryRequest(
		t, mux, "POST", "/api/libraries/unknown/scan",
		nil, 404,
	)
}
