package database

import (
	"database/sql"
	"hermes/internal/scanner"
	"path/filepath"
	"testing"
)

// newLibraryTestDB creates an isolated database containing two libraries.
func newLibraryTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Open(filepath.Join(t.TempDir(), "libraries.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
UPDATE libraries
SET root_path = '/test/comics'
WHERE id = 'default';

INSERT INTO libraries (id, name, root_path, type)
VALUES ('manga', 'Manga', '/test/manga', 'manga');
`)

	if err != nil {
		t.Fatal(err)
	}

	return db
}

// testLibraryBook creates deterministic metadata for a simulated book.
func testLibraryBook(libraryID, root, relative string) scanner.Book {
	return scanner.Book{
		ID:           scanner.BookID(libraryID, relative),
		Title:        relative,
		Path:         root + "/" + relative,
		RelativePath: relative,
		Format:       "cbz",
		Size:         1000,
		Modified:     12345,
	}
}

// mustSyncLibrary synchronizes a library or fails the current test.
func mustSyncLibrary(
	t *testing.T,
	db *sql.DB,
	libraryID string,
	books []scanner.Book,
) SyncResult {
	t.Helper()

	result, err := SyncLibraryByID(db, libraryID, books)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

// TestIndependentLibrarySync verifies that scanning manga does not
// mark existing comics unavailable or change their reading progress.
func TestIndependentLibrarySync(t *testing.T) {
	db := newLibraryTestDB(t)

	comic := testLibraryBook(
		DefaultLibraryID, "/test/comics", "Series/01.cbz",
	)

	manga := testLibraryBook(
		"manga", "/test/manga", "Series/01.cbz",
	)

	mustSyncLibrary(t, db, DefaultLibraryID, []scanner.Book{comic})

	if err := UpdatePageCount(db, comic.ID, 100); err != nil {
		t.Fatal(err)
	}

	if err := SaveProgress(db, comic.ID, 42, false); err != nil {
		t.Fatal(err)
	}

	result := mustSyncLibrary(
		t, db, "manga", []scanner.Book{manga},
	)

	if result.Added != 1 || result.Missing != 0 {
		t.Fatalf("Unexpected manga scan: %+v", result)
	}

	if _, err := GetBook(db, comic.ID); err != nil {
		t.Fatal("Comic became unavailable after manga scan")
	}

	progress, err := GetProgress(db, comic.ID)
	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 42 || progress.Completed {
		t.Fatal("Comic reading progress changed")
	}
}

// TestLibraryMissingIsolation verifies that missing-file detection
// only affects books owned by the scanned library.
func TestLibraryMissingIsolation(t *testing.T) {
	db := newLibraryTestDB(t)

	comic := testLibraryBook(
		DefaultLibraryID, "/test/comics", "comic.cbz",
	)

	first := testLibraryBook(
		"manga", "/test/manga", "first.cbz",
	)

	second := testLibraryBook(
		"manga", "/test/manga", "second.cbz",
	)

	mustSyncLibrary(t, db, DefaultLibraryID, []scanner.Book{comic})
	mustSyncLibrary(t, db, "manga", []scanner.Book{first, second})

	result := mustSyncLibrary(
		t, db, "manga", []scanner.Book{second},
	)

	if result.Missing != 1 {
		t.Fatalf("Expected one missing manga: %+v", result)
	}

	if _, err := GetBook(db, first.ID); err != sql.ErrNoRows {
		t.Fatal("Missing manga was not marked unavailable")
	}

	if _, err := GetBook(db, comic.ID); err != nil {
		t.Fatal("Independent comic became unavailable")
	}
}

// TestLibraryRestoreProgress verifies that restoring a missing book
// preserves its existing reading position.
func TestLibraryRestoreProgress(t *testing.T) {
	db := newLibraryTestDB(t)

	first := testLibraryBook(
		"manga", "/test/manga", "first.cbz",
	)

	second := testLibraryBook(
		"manga", "/test/manga", "second.cbz",
	)

	mustSyncLibrary(t, db, "manga", []scanner.Book{first, second})

	if err := UpdatePageCount(db, first.ID, 200); err != nil {
		t.Fatal(err)
	}

	if err := SaveProgress(db, first.ID, 75, false); err != nil {
		t.Fatal(err)
	}

	mustSyncLibrary(t, db, "manga", []scanner.Book{second})

	result := mustSyncLibrary(
		t, db, "manga", []scanner.Book{first, second},
	)

	if result.Restored != 1 {
		t.Fatalf("Expected one restored book: %+v", result)
	}

	book, err := GetBook(db, first.ID)
	if err != nil {
		t.Fatal(err)
	}

	if book.PageCount != 200 || book.CurrentPage != 75 {
		t.Fatal("Restoration changed existing book progress")
	}
}

// TestEmptyLibrarySync verifies that an empty scan cannot mark
// an entire collection unavailable.
func TestEmptyLibrarySync(t *testing.T) {
	db := newLibraryTestDB(t)

	comic := testLibraryBook(
		DefaultLibraryID, "/test/comics", "comic.cbz",
	)

	mustSyncLibrary(t, db, DefaultLibraryID, []scanner.Book{comic})

	if _, err := SyncLibraryByID(
		db, DefaultLibraryID, nil,
	); err == nil {
		t.Fatal("Empty scan was accepted")
	}

	if _, err := GetBook(db, comic.ID); err != nil {
		t.Fatal("Empty scan affected existing book")
	}
}

// TestUnknownLibrarySync verifies that an unregistered library
// cannot import books into the database.
func TestUnknownLibrarySync(t *testing.T) {
	db := newLibraryTestDB(t)

	book := testLibraryBook(
		"unknown", "/test/unknown", "book.cbz",
	)

	if _, err := SyncLibraryByID(
		db, "unknown", []scanner.Book{book},
	); err == nil {
		t.Fatal("Unknown library was accepted")
	}
}

// TestCrossLibraryOwnership verifies that another library cannot
// claim a file already owned by the original library.
func TestCrossLibraryOwnership(t *testing.T) {
	db := newLibraryTestDB(t)

	comic := testLibraryBook(
		DefaultLibraryID, "/test/comics", "comic.cbz",
	)

	conflict := testLibraryBook(
		"manga", "/test/comics", "comic.cbz",
	)

	mustSyncLibrary(t, db, DefaultLibraryID, []scanner.Book{comic})

	if _, err := SyncLibraryByID(
		db, "manga", []scanner.Book{conflict},
	); err == nil {
		t.Fatal("Conflicting ownership was accepted")
	}

	if _, err := GetBook(db, comic.ID); err != nil {
		t.Fatal("Ownership conflict affected original book")
	}
}

// TestInvalidLibraryBookIdentity verifies that a book cannot
// be synchronized using another library's identity.
func TestInvalidLibraryBookIdentity(t *testing.T) {
	db := newLibraryTestDB(t)

	book := testLibraryBook(
		DefaultLibraryID, "/test/comics", "comic.cbz",
	)

	if _, err := SyncLibraryByID(
		db, "manga", []scanner.Book{book},
	); err == nil {
		t.Fatal("Incorrect book identity was accepted")
	}
}

// TestDuplicateLibraryBook verifies that duplicate book identities
// cause the entire synchronization transaction to roll back.
func TestDuplicateLibraryBook(t *testing.T) {
	db := newLibraryTestDB(t)

	book := testLibraryBook(
		"manga", "/test/manga", "book.cbz",
	)

	if _, err := SyncLibraryByID(
		db, "manga", []scanner.Book{book, book},
	); err == nil {
		t.Fatal("Duplicate book identity was accepted")
	}

	if _, err := GetBook(db, book.ID); err != sql.ErrNoRows {
		t.Fatal("Failed synchronization was not rolled back")
	}
}

// TestLegacySyncIsolation verifies that the original importer
// remains restricted to the default library.
func TestLegacySyncIsolation(t *testing.T) {
	db := newLibraryTestDB(t)

	comic := testLibraryBook(
		DefaultLibraryID, "/test/comics", "comic.cbz",
	)

	manga := testLibraryBook(
		"manga", "/test/manga", "manga.cbz",
	)

	mustSyncLibrary(t, db, "manga", []scanner.Book{manga})

	if _, err := SyncLibrary(
		db, []scanner.Book{comic},
	); err != nil {
		t.Fatal(err)
	}

	if _, err := GetBook(db, manga.ID); err != nil {
		t.Fatal("Legacy importer affected manga library")
	}
}

// TestLibraryPageCountInvalidation verifies that archive metadata
// changes invalidate cached page counts while preserving progress
// and leaving independent libraries unaffected.
func TestLibraryPageCountInvalidation(t *testing.T) {
	tests := []struct {
		name           string
		sizeDelta      int64
		timeDelta      int64
		expectedPage   int
		expectedUpdate int
	}{
		{"Unchanged", 0, 0, 100, 0},
		{"SizeChanged", 500, 0, 0, 1},
		{"ModifiedChanged", 0, 1000, 0, 1},
		{"BothChanged", 500, 1000, 0, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := newLibraryTestDB(t)

			comic := testLibraryBook(
				DefaultLibraryID, "/test/comics", "comic.cbz",
			)

			manga := testLibraryBook(
				"manga", "/test/manga", "manga.cbz",
			)

			mustSyncLibrary(
				t, db, DefaultLibraryID, []scanner.Book{comic},
			)

			mustSyncLibrary(
				t, db, "manga", []scanner.Book{manga},
			)

			if err := UpdatePageCount(db, comic.ID, 100); err != nil {
				t.Fatal(err)
			}

			if err := SaveProgress(db, comic.ID, 42, false); err != nil {
				t.Fatal(err)
			}

			if err := UpdatePageCount(db, manga.ID, 200); err != nil {
				t.Fatal(err)
			}

			if err := SaveProgress(db, manga.ID, 75, false); err != nil {
				t.Fatal(err)
			}

			comic.Size += tc.sizeDelta
			comic.Modified += tc.timeDelta

			result := mustSyncLibrary(
				t, db, DefaultLibraryID, []scanner.Book{comic},
			)

			if result.Updated != tc.expectedUpdate ||
				result.Unchanged != 1-tc.expectedUpdate ||
				result.Added != 0 ||
				result.Missing != 0 {
				t.Fatalf("Unexpected scan result: %+v", result)
			}

			book, err := GetBook(db, comic.ID)
			if err != nil {
				t.Fatal(err)
			}

			if book.PageCount != tc.expectedPage {
				t.Fatalf(
					"Expected page count %d, got %d",
					tc.expectedPage, book.PageCount,
				)
			}

			progress, err := GetProgress(db, comic.ID)
			if err != nil {
				t.Fatal(err)
			}

			if progress.CurrentPage != 42 || progress.Completed {
				t.Fatal("Comic reading progress changed")
			}

			other, err := GetBook(db, manga.ID)
			if err != nil {
				t.Fatal(err)
			}

			if other.PageCount != 200 ||
				other.CurrentPage != 75 ||
				other.Completed {
				t.Fatal("Independent manga metadata or progress changed")
			}
		})
	}
}

// TestLibraryMixedScanRollback verifies that a failed scan
// rolls back metadata updates and new books while preserving
// existing reading progress and availability.
func TestLibraryMixedScanRollback(t *testing.T) {
	db := newLibraryTestDB(t)

	original := testLibraryBook(
		DefaultLibraryID, "/test/comics", "original.cbz",
	)

	untouched := testLibraryBook(
		DefaultLibraryID, "/test/comics", "untouched.cbz",
	)

	mustSyncLibrary(
		t, db, DefaultLibraryID,
		[]scanner.Book{original, untouched},
	)

	if err := UpdatePageCount(db, original.ID, 100); err != nil {
		t.Fatal(err)
	}

	if err := SaveProgress(db, original.ID, 42, false); err != nil {
		t.Fatal(err)
	}

	updated := original
	updated.Size += 500
	updated.Modified += 1000

	added := testLibraryBook(
		DefaultLibraryID, "/test/comics", "new.cbz",
	)

	invalid := testLibraryBook(
		DefaultLibraryID, "/test/comics", "invalid.cbz",
	)

	invalid.ID = "invalid-identity"

	if _, err := SyncLibraryByID(
		db, DefaultLibraryID,
		[]scanner.Book{updated, added, invalid},
	); err == nil {
		t.Fatal("Invalid mixed scan was accepted")
	}

	book, err := GetBook(db, original.ID)
	if err != nil {
		t.Fatal(err)
	}

	if book.Size != original.Size ||
		book.Modified != original.Modified ||
		book.PageCount != 100 ||
		book.CurrentPage != 42 ||
		book.Completed {
		t.Fatal("Failed scan changed original book metadata or progress")
	}

	if _, err := GetBook(db, added.ID); err != sql.ErrNoRows {
		t.Fatal("Failed scan retained newly added book")
	}

	if _, err := GetBook(db, untouched.ID); err != nil {
		t.Fatal("Failed scan affected untouched book")
	}

	library, err := GetLibrary(db, DefaultLibraryID)
	if err != nil {
		t.Fatal(err)
	}

	if library.BookCount != 2 {
		t.Fatal("Failed scan changed library book count")
	}

	var total int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM books WHERE library_id = ?",
		DefaultLibraryID,
	).Scan(&total); err != nil {
		t.Fatal(err)
	}

	if total != 2 {
		t.Fatal("Failed scan retained unexpected database records")
	}
}
