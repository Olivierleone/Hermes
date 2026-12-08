package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// TestLegacyLibraryMigration verifies that upgrading a legacy database
// preserves book identity, metadata and existing reading progress.
func TestLegacyLibraryMigration(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "legacy.db")

	legacy, err := sql.Open("sqlite", filename)
	if err != nil {
		t.Fatal(err)
	}

	if err := initialize(legacy); err != nil {
		legacy.Close()
		t.Fatal(err)
	}

	_, err = legacy.Exec(`
INSERT INTO books
(id, title, path, relative_path, format, size, modified, page_count)
VALUES
('original-id', 'Original Comic', '/test/comic.cbz',
 'comic.cbz', 'cbz', 5000, 12345, 250);

INSERT INTO reading_progress
(book_id, current_page, completed)
VALUES ('original-id', 75, 0);
`)

	if err != nil {
		legacy.Close()
		t.Fatal(err)
	}

	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	book, err := GetBook(db, "original-id")
	if err != nil {
		t.Fatal(err)
	}

	if book.ID != "original-id" ||
		book.PageCount != 250 ||
		book.Size != 5000 ||
		book.Modified != 12345 {
		t.Fatalf("Book metadata changed: %+v", book)
	}

	progress, err := GetProgress(db, "original-id")
	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 75 || progress.Completed {
		t.Fatalf("Reading progress changed: %+v", progress)
	}

	var libraryID string

	err = db.QueryRow(`
SELECT library_id FROM books WHERE id = ?
`, "original-id").Scan(&libraryID)

	if err != nil {
		t.Fatal(err)
	}

	if libraryID != DefaultLibraryID {
		t.Fatalf("Unexpected library ownership: %s", libraryID)
	}
}

// TestLibraryMigrationIdempotent verifies that repeated migrations
// do not duplicate the default library or reset its configuration.
func TestLibraryMigrationIdempotent(t *testing.T) {
	db := newProgressTestDB(t)

	_, err := db.Exec(`
UPDATE libraries
SET name = 'My Comics', root_path = '/test/comics'
WHERE id = ?
`, DefaultLibraryID)

	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		if err := migrateLibraries(db); err != nil {
			t.Fatal(err)
		}
	}

	var count int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM libraries",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("Expected one library, got %d", count)
	}

	var name, root string

	err = db.QueryRow(`
SELECT name, root_path FROM libraries WHERE id = ?
`, DefaultLibraryID).Scan(&name, &root)

	if err != nil {
		t.Fatal(err)
	}

	if name != "My Comics" || root != "/test/comics" {
		t.Fatal("Migration overwrote library configuration")
	}
}

// TestFreshLibraryDatabase verifies that a new database contains
// the default library and supports library-owned book records.
func TestFreshLibraryDatabase(t *testing.T) {
	db := newProgressTestDB(t)

	var count int

	err := db.QueryRow(`
SELECT COUNT(*) FROM libraries WHERE id = ?
`, DefaultLibraryID).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("Default library was not created")
	}

	err = db.QueryRow(`
SELECT COUNT(*) FROM books WHERE library_id = ?
`, DefaultLibraryID).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 3 {
		t.Fatalf("Expected three default-library books, got %d", count)
	}
}
