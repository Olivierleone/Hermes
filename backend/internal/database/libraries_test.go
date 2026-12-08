package database

import (
	"hermes/internal/scanner"
	"os"
	"path/filepath"
	"testing"
)

// TestConfigureDefaultLibrary verifies initial configuration
// of the migrated default library.
func TestConfigureDefaultLibrary(t *testing.T) {
	db := newLibraryTestDB(t)
	root := t.TempDir()

	if _, err := db.Exec(
		"UPDATE libraries SET root_path = '' WHERE id = 'default'",
	); err != nil {
		t.Fatal(err)
	}

	library, err := ConfigureLibrary(
		db, DefaultLibraryID, "Comics", root, "comics",
	)
	if err != nil {
		t.Fatal(err)
	}

	if library.ID != DefaultLibraryID || library.RootPath == "" {
		t.Fatalf("Incorrect library configuration: %+v", library)
	}
}

// TestCreateLibrary verifies registration of a new collection
// with its own stable identity and category.
func TestCreateLibrary(t *testing.T) {
	db := newLibraryTestDB(t)

	library, err := CreateLibrary(
		db, "Japanese Manga", t.TempDir(), "manga",
	)
	if err != nil {
		t.Fatal(err)
	}

	if library.ID == "" ||
		library.ID == DefaultLibraryID ||
		library.Type != "manga" ||
		library.Name != "Japanese Manga" {
		t.Fatalf("Unexpected library: %+v", library)
	}
}

// TestDuplicateLibraryRoot verifies that the same directory
// cannot be registered more than once.
func TestDuplicateLibraryRoot(t *testing.T) {
	db := newLibraryTestDB(t)
	root := t.TempDir()

	if _, err := CreateLibrary(
		db, "First", root, "comics",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := CreateLibrary(
		db, "Second", root, "manga",
	); err == nil {
		t.Fatal("Duplicate library root was accepted")
	}
}

// TestNestedLibraryRoot verifies protection against nested
// libraries in both parent and child directions.
func TestNestedLibraryRoot(t *testing.T) {
	for _, childFirst := range []bool{false, true} {
		db := newLibraryTestDB(t)
		parent := t.TempDir()
		child := filepath.Join(parent, "nested")

		if err := os.MkdirAll(child, 0755); err != nil {
			t.Fatal(err)
		}

		first, second := parent, child

		if childFirst {
			first, second = child, parent
		}

		if _, err := CreateLibrary(
			db, "First", first, "comics",
		); err != nil {
			t.Fatal(err)
		}

		if _, err := CreateLibrary(
			db, "Second", second, "manga",
		); err == nil {
			t.Fatal("Overlapping library root was accepted")
		}
	}
}

// TestSiblingLibraryRoots verifies that similarly named
// directories are not incorrectly considered overlapping.
func TestSiblingLibraryRoots(t *testing.T) {
	db := newLibraryTestDB(t)
	parent := t.TempDir()

	for _, name := range []string{"Comics", "Comics2"} {
		root := filepath.Join(parent, name)

		if err := os.MkdirAll(root, 0755); err != nil {
			t.Fatal(err)
		}

		if _, err := CreateLibrary(
			db, name, root, "comics",
		); err != nil {
			t.Fatal(err)
		}
	}
}

// TestInvalidLibraryRoot verifies rejection of empty,
// nonexistent and non-directory paths.
func TestInvalidLibraryRoot(t *testing.T) {
	db := newLibraryTestDB(t)
	root := t.TempDir()
	file := filepath.Join(root, "book.cbz")

	if err := os.WriteFile(file, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		"",
		file,
		filepath.Join(root, "missing"),
	} {
		if _, err := CreateLibrary(
			db, "Invalid", path, "comics",
		); err == nil {
			t.Fatalf("Accepted invalid root: %q", path)
		}
	}
}

// TestInvalidLibraryDetails verifies name and category validation.
func TestInvalidLibraryDetails(t *testing.T) {
	db := newLibraryTestDB(t)
	root := t.TempDir()

	if _, err := CreateLibrary(
		db, "", root, "comics",
	); err == nil {
		t.Fatal("Accepted empty library name")
	}

	if _, err := CreateLibrary(
		db, "Invalid", root, "unknown",
	); err == nil {
		t.Fatal("Accepted invalid library type")
	}
}

// TestLibraryRootChangeRejected protects existing collections
// from accidental relocation.
func TestLibraryRootChangeRejected(t *testing.T) {
	db := newLibraryTestDB(t)

	library, err := CreateLibrary(
		db, "Manga", t.TempDir(), "manga",
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ConfigureLibrary(
		db, library.ID, "Manga", t.TempDir(), "manga",
	); err == nil {
		t.Fatal("Unexpectedly allowed library relocation")
	}

	current, err := GetLibrary(db, library.ID)
	if err != nil {
		t.Fatal(err)
	}

	if current.RootPath != library.RootPath {
		t.Fatal("Original library root changed")
	}
}

// TestLibraryRename verifies display settings can change
// without changing the library identity or root.
func TestLibraryRename(t *testing.T) {
	db := newLibraryTestDB(t)

	library, err := CreateLibrary(
		db, "Manga", t.TempDir(), "manga",
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := ConfigureLibrary(
		db, library.ID, "My Manga",
		library.RootPath, "manga",
	)
	if err != nil {
		t.Fatal(err)
	}

	if updated.ID != library.ID ||
		updated.RootPath != library.RootPath ||
		updated.Name != "My Manga" {
		t.Fatalf("Incorrect library update: %+v", updated)
	}
}

// TestDefaultLibraryRequired verifies that additional collections
// cannot be created before the original root is configured.
func TestDefaultLibraryRequired(t *testing.T) {
	db := newLibraryTestDB(t)

	if _, err := db.Exec(
		"UPDATE libraries SET root_path = '' WHERE id = 'default'",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := CreateLibrary(
		db, "Manga", t.TempDir(), "manga",
	); err == nil {
		t.Fatal("Accepted library before default configuration")
	}
}

// TestLibraryBookCounts verifies that available books are counted
// independently for each collection.
func TestLibraryBookCounts(t *testing.T) {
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

	libraries, err := ListLibraries(db)
	if err != nil {
		t.Fatal(err)
	}

	counts := make(map[string]int)

	for _, library := range libraries {
		counts[library.ID] = library.BookCount
	}

	if counts[DefaultLibraryID] != 1 || counts["manga"] != 2 {
		t.Fatalf("Incorrect library counts: %+v", counts)
	}

	mustSyncLibrary(t, db, "manga", []scanner.Book{second})

	library, err := GetLibrary(db, "manga")
	if err != nil {
		t.Fatal(err)
	}

	if library.BookCount != 1 {
		t.Fatal("Unavailable books included in library count")
	}
}

// TestLegacyLibraryRootMismatch verifies that migrated books
// cannot be associated with an incorrect root directory.
func TestLegacyLibraryRootMismatch(t *testing.T) {
	db := newLibraryTestDB(t)

	original := t.TempDir()
	wrong := t.TempDir()

	if _, err := db.Exec(
		"UPDATE libraries SET root_path = '' WHERE id = ?",
		DefaultLibraryID,
	); err != nil {
		t.Fatal(err)
	}

	book := testLibraryBook(
		DefaultLibraryID, original, "book.cbz",
	)

	mustSyncLibrary(
		t, db, DefaultLibraryID, []scanner.Book{book},
	)

	if _, err := ConfigureLibrary(
		db, DefaultLibraryID, "Wrong Library", wrong, "comics",
	); err == nil {
		t.Fatal("Accepted incorrect legacy library root")
	}

	library, err := GetLibrary(db, DefaultLibraryID)
	if err != nil {
		t.Fatal(err)
	}

	if library.RootPath != "" {
		t.Fatal("Rejected configuration changed library root")
	}

	if _, err := GetBook(db, book.ID); err != nil {
		t.Fatal("Rejected configuration affected existing book")
	}
}

// TestLegacyLibraryCorrectRoot verifies that the original
// directory can be configured without changing book identities.
func TestLegacyLibraryCorrectRoot(t *testing.T) {
	db := newLibraryTestDB(t)

	root, err := normalizeLibraryRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(
		"UPDATE libraries SET root_path = '' WHERE id = ?",
		DefaultLibraryID,
	); err != nil {
		t.Fatal(err)
	}

	book := testLibraryBook(
		DefaultLibraryID, root, "book.cbz",
	)

	mustSyncLibrary(
		t, db, DefaultLibraryID, []scanner.Book{book},
	)

	library, err := ConfigureLibrary(
		db, DefaultLibraryID, "Comics", root, "comics",
	)
	if err != nil {
		t.Fatal(err)
	}

	if library.RootPath != root || library.BookCount != 1 {
		t.Fatalf("Incorrect legacy configuration: %+v", library)
	}

	if _, err := GetBook(db, book.ID); err != nil {
		t.Fatal("Legacy book identity was not preserved")
	}
}

// TestLibraryRootSymlinkAlias verifies that an existing
// collection cannot be registered again through a symlink.
func TestLibraryRootSymlinkAlias(t *testing.T) {
	db := newLibraryTestDB(t)

	root := t.TempDir()
	alias := filepath.Join(t.TempDir(), "alias")

	if err := os.Symlink(root, alias); err != nil {
		t.Skipf("Symlink creation unavailable: %v", err)
	}

	if _, err := CreateLibrary(
		db, "Original", root, "comics",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := CreateLibrary(
		db, "Alias", alias, "manga",
	); err == nil {
		t.Fatal("Duplicate library accepted through symlink")
	}
}
