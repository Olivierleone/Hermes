package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/scanner"
)

// createScanFile creates a placeholder archive for scanner tests.
// Archive contents are not required because discovery uses metadata.
func createScanFile(t *testing.T, root, relative string) string {
	t.Helper()

	filename := filepath.Join(root, relative)

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filename, []byte("test archive"), 0600); err != nil {
		t.Fatal(err)
	}

	return filename
}

// newScanTestDB creates two independently configured libraries
// using real temporary directories.
func newScanTestDB(t *testing.T) (*sql.DB, Library, Library) {
	t.Helper()

	db, err := Open(filepath.Join(t.TempDir(), "scan.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	comics, err := ConfigureLibrary(
		db, DefaultLibraryID, "Comics", t.TempDir(), "comics",
	)
	if err != nil {
		t.Fatal(err)
	}

	manga, err := CreateLibrary(
		db, "Manga", t.TempDir(), "manga",
	)
	if err != nil {
		t.Fatal(err)
	}

	return db, comics, manga
}

// TestRegisteredLibraryScan verifies the complete discovery
// and synchronization workflow.
func TestRegisteredLibraryScan(t *testing.T) {
	db, comics, _ := newScanTestDB(t)

	createScanFile(t, comics.RootPath, "Series/01.cbz")
	createScanFile(t, comics.RootPath, "Series/02.cbr")
	createScanFile(t, comics.RootPath, "ignored.txt")

	result, err := ScanRegisteredLibrary(db, comics.ID)
	if err != nil {
		t.Fatal(err)
	}

	if result.Added != 2 || result.Total != 2 {
		t.Fatalf("Unexpected scan result: %+v", result)
	}

	library, err := GetLibrary(db, comics.ID)
	if err != nil {
		t.Fatal(err)
	}

	if library.BookCount != 2 {
		t.Fatal("Incorrect library book count")
	}
}

// TestRegisteredLibraryRescan verifies that unchanged files
// are not duplicated during repeated scans.
func TestRegisteredLibraryRescan(t *testing.T) {
	db, comics, _ := newScanTestDB(t)

	createScanFile(t, comics.RootPath, "book.cbz")

	if _, err := ScanRegisteredLibrary(db, comics.ID); err != nil {
		t.Fatal(err)
	}

	result, err := ScanRegisteredLibrary(db, comics.ID)
	if err != nil {
		t.Fatal(err)
	}

	if result.Unchanged != 1 || result.Added != 0 {
		t.Fatalf("Unexpected rescan: %+v", result)
	}
}

// TestRegisteredScanIsolation verifies that separate roots
// containing identical relative paths remain independent.
func TestRegisteredScanIsolation(t *testing.T) {
	db, comics, manga := newScanTestDB(t)

	relative := "Series/01.cbz"

	createScanFile(t, comics.RootPath, relative)
	createScanFile(t, manga.RootPath, relative)

	if _, err := ScanRegisteredLibrary(db, comics.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := ScanRegisteredLibrary(db, manga.ID); err != nil {
		t.Fatal(err)
	}

	for _, library := range []Library{comics, manga} {
		id := scanner.BookID(library.ID, relative)

		if _, err := GetBook(db, id); err != nil {
			t.Fatal(err)
		}
	}
}

// TestRegisteredScanMissingBook verifies that removed files
// become unavailable without affecting other libraries.
func TestRegisteredScanMissingBook(t *testing.T) {
	db, comics, manga := newScanTestDB(t)

	createScanFile(t, comics.RootPath, "comic.cbz")

	removed := createScanFile(t, manga.RootPath, "first.cbz")
	createScanFile(t, manga.RootPath, "second.cbz")

	for _, library := range []Library{comics, manga} {
		if _, err := ScanRegisteredLibrary(db, library.ID); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Remove(removed); err != nil {
		t.Fatal(err)
	}

	result, err := ScanRegisteredLibrary(db, manga.ID)
	if err != nil {
		t.Fatal(err)
	}

	if result.Missing != 1 {
		t.Fatalf("Unexpected missing count: %+v", result)
	}

	comicID := scanner.BookID(comics.ID, "comic.cbz")

	if _, err := GetBook(db, comicID); err != nil {
		t.Fatal("Manga scan affected Comics")
	}
}

// TestRegisteredScanEmptyRoot protects existing records
// when a library directory becomes empty.
func TestRegisteredScanEmptyRoot(t *testing.T) {
	db, comics, _ := newScanTestDB(t)

	filename := createScanFile(t, comics.RootPath, "book.cbz")

	if _, err := ScanRegisteredLibrary(db, comics.ID); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(filename); err != nil {
		t.Fatal(err)
	}

	if _, err := ScanRegisteredLibrary(db, comics.ID); err == nil {
		t.Fatal("Empty scan was accepted")
	}

	id := scanner.BookID(comics.ID, "book.cbz")

	if _, err := GetBook(db, id); err != nil {
		t.Fatal("Empty scan affected existing book")
	}
}

// TestRegisteredScanUnavailableRoot protects library records
// when the configured storage directory disappears.
func TestRegisteredScanUnavailableRoot(t *testing.T) {
	db, comics, _ := newScanTestDB(t)

	createScanFile(t, comics.RootPath, "book.cbz")

	if _, err := ScanRegisteredLibrary(db, comics.ID); err != nil {
		t.Fatal(err)
	}

	if err := os.RemoveAll(comics.RootPath); err != nil {
		t.Fatal(err)
	}

	if _, err := ScanRegisteredLibrary(db, comics.ID); err == nil {
		t.Fatal("Unavailable root was accepted")
	}

	id := scanner.BookID(comics.ID, "book.cbz")

	if _, err := GetBook(db, id); err != nil {
		t.Fatal("Unavailable storage affected existing book")
	}
}

// TestUnconfiguredLibraryScan verifies that a library without
// a configured directory cannot be scanned.
func TestUnconfiguredLibraryScan(t *testing.T) {
	db := newProgressTestDB(t)

	if _, err := ScanRegisteredLibrary(db, DefaultLibraryID); err == nil {
		t.Fatal("Unconfigured library scan was accepted")
	}
}

// TestUnknownRegisteredScan verifies that nonexistent library
// IDs cannot initiate scans.
func TestUnknownRegisteredScan(t *testing.T) {
	db, _, _ := newScanTestDB(t)

	if _, err := ScanRegisteredLibrary(db, "unknown"); err == nil {
		t.Fatal("Unknown library scan was accepted")
	}
}

// TestRegisteredScanChangedCanonicalRoot verifies that replacing
// a registered directory with a symlink cannot redirect a scan.
func TestRegisteredScanChangedCanonicalRoot(t *testing.T) {
	db, comics, _ := newScanTestDB(t)

	createScanFile(t, comics.RootPath, "original.cbz")

	if _, err := ScanRegisteredLibrary(db, comics.ID); err != nil {
		t.Fatal(err)
	}

	replacement := t.TempDir()

	createScanFile(t, replacement, "unexpected.cbz")

	if err := os.RemoveAll(comics.RootPath); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(replacement, comics.RootPath); err != nil {
		t.Skipf("Symlink creation unavailable: %v", err)
	}

	if _, err := ScanRegisteredLibrary(db, comics.ID); err == nil {
		t.Fatal("Changed canonical root was accepted")
	}

	originalID := scanner.BookID(comics.ID, "original.cbz")

	if _, err := GetBook(db, originalID); err != nil {
		t.Fatal("Rejected scan affected existing book")
	}

	library, err := GetLibrary(db, comics.ID)
	if err != nil {
		t.Fatal(err)
	}

	if library.BookCount != 1 {
		t.Fatal("Rejected scan changed library book count")
	}

	var count int

	err = db.QueryRow(
		"SELECT COUNT(*) FROM books WHERE library_id = ? AND relative_path = ?",
		comics.ID,
		"unexpected.cbz",
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("Rejected scan imported unexpected book")
	}
}
