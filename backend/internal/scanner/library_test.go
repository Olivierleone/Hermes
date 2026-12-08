package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// TestLegacyBookIdentity verifies compatibility with original
// single-library book IDs.
func TestLegacyBookIdentity(t *testing.T) {
	path := "Batman/01.cbz"

	hash := sha256.Sum256([]byte(path))
	expected := hex.EncodeToString(hash[:])

	if BookID(LegacyLibraryID, path) != expected {
		t.Fatal("Legacy book identity changed")
	}
}

// TestIndependentLibraryIdentities verifies that identical paths
// in separate libraries generate different identities.
func TestIndependentLibraryIdentities(t *testing.T) {
	path := "Series/01.cbz"

	ids := []string{
		BookID(LegacyLibraryID, path),
		BookID("manga", path),
		BookID("collection", path),
	}

	seen := make(map[string]bool)

	for _, id := range ids {
		if seen[id] {
			t.Fatal("Duplicate book identity across libraries")
		}

		seen[id] = true
	}
}

// TestDeterministicBookIdentity verifies stable identities
// across repeated scans.
func TestDeterministicBookIdentity(t *testing.T) {
	first := BookID("manga", "Series/01.cbz")
	second := BookID("manga", "Series/01.cbz")

	if first != second {
		t.Fatal("Book identity is not deterministic")
	}
}

// TestNormalizedBookIdentity verifies consistent slash handling.
func TestNormalizedBookIdentity(t *testing.T) {
	a := BookID("manga", "Series/01.cbz")
	b := BookID("manga", `Series\01.cbz`)

	if filepath.Separator == '\\' {
		if a != b {
			t.Fatal("Windows path separators changed identity")
		}
	} else {
		if a == b {
			t.Fatal("Literal backslash caused an identity collision")
		}
	}
}

// TestScanLibrary verifies library-specific identities using
// real temporary directories and discovered archive filenames.
func TestScanLibrary(t *testing.T) {
	root := t.TempDir()

	filename := filepath.Join(root, "book.cbz")

	if err := os.WriteFile(filename, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}

	original, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}

	comics, err := ScanLibrary(LegacyLibraryID, root)
	if err != nil {
		t.Fatal(err)
	}

	manga, err := ScanLibrary("manga", root)
	if err != nil {
		t.Fatal(err)
	}

	if len(original) != 1 || len(comics) != 1 || len(manga) != 1 {
		t.Fatal("Unexpected number of discovered books")
	}

	if original[0].ID != comics[0].ID {
		t.Fatal("Default library identity changed")
	}

	if comics[0].ID == manga[0].ID {
		t.Fatal("Separate libraries share a book identity")
	}

	if comics[0].Path != manga[0].Path {
		t.Fatal("Scanning unexpectedly modified file metadata")
	}
}

// TestEmptyLibraryID verifies that scans cannot proceed without
// a library identity.
func TestEmptyLibraryID(t *testing.T) {
	if _, err := ScanLibrary("", t.TempDir()); err == nil {
		t.Fatal("Accepted empty library ID")
	}
}

// TestWhitespaceLibraryID rejects whitespace-only identities.
func TestWhitespaceLibraryID(t *testing.T) {
	if _, err := ScanLibrary("   ", t.TempDir()); err == nil {
		t.Fatal("Accepted whitespace-only library ID")
	}
}

// TestNullLibraryID rejects identities containing a NUL character.
func TestNullLibraryID(t *testing.T) {
	if _, err := ScanLibrary("manga\x00invalid", t.TempDir()); err == nil {
		t.Fatal("Accepted library ID containing NUL")
	}
}

// TestEmptyLibraryRoot rejects blank library scan roots.
func TestEmptyLibraryRoot(t *testing.T) {
	for _, root := range []string{"", "   ", "\t"} {
		if _, err := ScanLibrary("manga", root); err == nil {
			t.Fatalf("Accepted invalid library root: %q", root)
		}
	}
}

// TestEmptyScannerRoot prevents accidental working directory scans.
func TestEmptyScannerRoot(t *testing.T) {
	for _, root := range []string{"", "   ", "\t"} {
		if _, err := Scan(root); err == nil {
			t.Fatalf("Accepted invalid scanner root: %q", root)
		}
	}
}

// TestLiteralBackslashIdentity verifies distinct Unix filenames
// retain separate identities and preserve legacy compatibility.
func TestLiteralBackslashIdentity(t *testing.T) {
	if filepath.Separator == '\\' {
		t.Skip("Literal backslash filenames require Unix")
	}

	root := t.TempDir()
	folder := filepath.Join(root, "Series")

	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}

	paths := []string{
		filepath.Join(folder, "01.cbz"),
		filepath.Join(root, `Series\01.cbz`),
	}

	for _, path := range paths {
		if err := os.WriteFile(path, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	original, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(original) != 2 {
		t.Fatal("Expected two distinct books")
	}

	legacy := make(map[string]string)

	for _, book := range original {
		legacy[book.RelativePath] = book.ID
	}

	for _, libraryID := range []string{LegacyLibraryID, "manga"} {
		books, err := ScanLibrary(libraryID, root)
		if err != nil {
			t.Fatal(err)
		}

		if len(books) != 2 {
			t.Fatal("Expected two distinct library books")
		}

		if books[0].ID == books[1].ID {
			t.Fatal("Distinct filenames share an identity")
		}

		if libraryID == LegacyLibraryID {
			for _, book := range books {
				if legacy[book.RelativePath] != book.ID {
					t.Fatal("Legacy identity changed")
				}
			}
		}
	}
}
