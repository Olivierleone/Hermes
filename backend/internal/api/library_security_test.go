package api

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestAllowedLibraryRoot verifies that approved directories
// and their descendants are accepted.
func TestAllowedLibraryRoot(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "Comics")

	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", root)

	for _, path := range []string{root, child} {
		if _, err := validateAllowedRoot(path); err != nil {
			t.Fatal(err)
		}
	}
}

// TestDenyUnconfiguredRoots verifies that an empty allowlist
// denies library directory access by default.
func TestDenyUnconfiguredRoots(t *testing.T) {
	t.Setenv("HERMES_ALLOWED_ROOTS", "")

	if _, err := validateAllowedRoot(t.TempDir()); err == nil {
		t.Fatal("Accepted directory without an allowlist")
	}
}

// TestDenyOutsideLibraryRoot verifies that directories outside
// the configured allowlist cannot be accessed.
func TestDenyOutsideLibraryRoot(t *testing.T) {
	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	if _, err := validateAllowedRoot(t.TempDir()); err == nil {
		t.Fatal("Accepted unauthorized directory")
	}
}

// TestDenySiblingLibraryRoot verifies that a similar directory
// name cannot bypass directory boundary checks.
func TestDenySiblingLibraryRoot(t *testing.T) {
	parent := t.TempDir()

	allowed := filepath.Join(parent, "Comics")
	outside := filepath.Join(parent, "ComicsPrivate")

	for _, path := range []string{allowed, outside} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", allowed)

	if _, err := validateAllowedRoot(outside); err == nil {
		t.Fatal("Accepted unauthorized sibling directory")
	}
}

// TestDenyDirectoryTraversal verifies that parent-directory
// traversal cannot escape the permitted storage root.
func TestDenyDirectoryTraversal(t *testing.T) {
	parent := t.TempDir()

	allowed := filepath.Join(parent, "allowed")
	outside := filepath.Join(parent, "private")

	for _, path := range []string{allowed, outside} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", allowed)

	traversal := allowed +
		string(filepath.Separator) + ".." +
		string(filepath.Separator) + "private"

	if _, err := validateAllowedRoot(traversal); err == nil {
		t.Fatal("Directory traversal was accepted")
	}
}

// TestDenyRelativeLibraryRoot verifies that library paths
// must be absolute.
func TestDenyRelativeLibraryRoot(t *testing.T) {
	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	if _, err := validateAllowedRoot("."); err == nil {
		t.Fatal("Accepted relative directory")
	}
}

// TestMultipleAllowedRoots verifies that the administrator
// can approve multiple independent storage locations.
func TestMultipleAllowedRoots(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()

	t.Setenv(
		"HERMES_ALLOWED_ROOTS",
		first+string(os.PathListSeparator)+second,
	)

	for _, path := range []string{first, second} {
		if _, err := validateAllowedRoot(path); err != nil {
			t.Fatal(err)
		}
	}
}

// TestDenySymlinkEscape verifies that symbolic links cannot
// redirect a permitted library into an unauthorized directory.
func TestDenySymlinkEscape(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(allowed, "escape")

	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("Symbolic link creation unavailable: %v", err)
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", allowed)

	if _, err := validateAllowedRoot(link); err == nil {
		t.Fatal("Symbolic link escaped permitted directory")
	}
}

// TestRejectUnauthorizedLibraryCreationAPI verifies that
// directory restrictions apply to HTTP creation requests.
func TestRejectUnauthorizedLibraryCreationAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	configureTestLibrary(t, mux, t.TempDir())

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	libraryRequest(
		t, mux, "POST", "/api/libraries",
		libraryInput{
			Name:     "Unauthorized",
			RootPath: t.TempDir(),
			Type:     "comics",
		},
		400,
	)
}

// TestRejectUnauthorizedLibraryConfigurationAPI verifies
// that configuration requests enforce the directory allowlist.
func TestRejectUnauthorizedLibraryConfigurationAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	libraryRequest(
		t, mux, "PUT", "/api/libraries/default",
		libraryInput{
			Name:     "Comics",
			RootPath: t.TempDir(),
			Type:     "comics",
		},
		400,
	)
}

// TestRevokedLibraryScanAPI verifies that an existing library
// cannot be scanned after its directory permission is revoked.
func TestRevokedLibraryScanAPI(t *testing.T) {
	mux := newLibraryTestServer(t)
	root := t.TempDir()

	configureTestLibrary(t, mux, root)

	if err := os.WriteFile(
		filepath.Join(root, "book.cbz"),
		[]byte("test archive"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	libraryRequest(
		t, mux, "POST",
		"/api/libraries/default/scan", nil, 200,
	)

	t.Setenv("HERMES_ALLOWED_ROOTS", "")

	libraryRequest(
		t, mux, "POST",
		"/api/libraries/default/scan", nil, 403,
	)
}

// TestRejectTrailingJSONAPI verifies that configuration
// requests cannot contain multiple JSON objects.
func TestRejectTrailingJSONAPI(t *testing.T) {
	mux := newLibraryTestServer(t)

	request := httptest.NewRequest(
		"POST",
		"/api/libraries",
		bytes.NewBufferString(
			`{"name":"Manga","type":"manga"} {}`,
		),
	)

	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != 400 {
		t.Fatal("Trailing JSON content was accepted")
	}

	if !bytes.Contains(
		response.Body.Bytes(),
		[]byte("Unexpected JSON content"),
	) {
		t.Fatal("Trailing JSON validation did not reject the request")
	}
}
