package database

import (
	"testing"

	"hermes/internal/scanner"
)

// TestRejectUnknownBookLibrary verifies that direct database
// inserts cannot assign books to nonexistent libraries.
func TestRejectUnknownBookLibrary(t *testing.T) {
	db := newLibraryTestDB(t)

	_, err := db.Exec(`
INSERT INTO books
(id, title, path, relative_path, format, size, modified, library_id)
VALUES
('invalid', 'Invalid Book', '/test/invalid.cbz',
 'invalid.cbz', 'cbz', 1000, 1, 'unknown')
`)

	if err == nil {
		t.Fatal("Accepted nonexistent library")
	}
}

// TestRejectBookOwnershipChange verifies that existing books
// cannot be reassigned to another library.
func TestRejectBookOwnershipChange(t *testing.T) {
	db := newLibraryTestDB(t)

	book := testLibraryBook(
		DefaultLibraryID, "/test/comics", "comic.cbz",
	)

	mustSyncLibrary(t, db, DefaultLibraryID, []scanner.Book{book})

	_, err := db.Exec(`
UPDATE books
SET library_id = 'manga'
WHERE id = ?
`, book.ID)

	if err == nil {
		t.Fatal("Allowed book ownership change")
	}

	var owner string

	err = db.QueryRow(`
SELECT library_id FROM books WHERE id = ?
`, book.ID).Scan(&owner)

	if err != nil {
		t.Fatal(err)
	}

	if owner != DefaultLibraryID {
		t.Fatal("Original ownership was modified")
	}
}

// TestRejectPopulatedLibraryDeletion verifies that a library
// containing books cannot be deleted.
func TestRejectPopulatedLibraryDeletion(t *testing.T) {
	db := newLibraryTestDB(t)

	book := testLibraryBook(
		"manga", "/test/manga", "book.cbz",
	)

	mustSyncLibrary(t, db, "manga", []scanner.Book{book})

	if err := UpdatePageCount(db, book.ID, 100); err != nil {
		t.Fatal(err)
	}

	if err := SaveProgress(db, book.ID, 45, false); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
DELETE FROM libraries WHERE id = 'manga'
`); err == nil {
		t.Fatal("Allowed deletion of populated library")
	}

	progress, err := GetProgress(db, book.ID)
	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 45 {
		t.Fatal("Reading progress changed")
	}
}

// TestProtectDefaultLibrary verifies that the original library
// cannot be deleted even when it contains no books.
func TestProtectDefaultLibrary(t *testing.T) {
	db := newLibraryTestDB(t)

	if _, err := db.Exec(`
DELETE FROM libraries WHERE id = 'default'
`); err == nil {
		t.Fatal("Allowed deletion of default library")
	}
}

// TestProtectLibraryIdentity verifies that registered library
// identifiers cannot be changed.
func TestProtectLibraryIdentity(t *testing.T) {
	db := newLibraryTestDB(t)

	if _, err := db.Exec(`
UPDATE libraries
SET id = 'changed'
WHERE id = 'manga'
`); err == nil {
		t.Fatal("Allowed library identity change")
	}
}

// TestAllowEmptyLibraryDeletion verifies that database protections
// permit removal of empty, non-default libraries.
func TestAllowEmptyLibraryDeletion(t *testing.T) {
	db := newLibraryTestDB(t)

	result, err := db.Exec(`
DELETE FROM libraries WHERE id = 'manga'
`)

	if err != nil {
		t.Fatal(err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("Empty library was not deleted")
	}
}

// TestProtectUnavailableBookOwnership verifies that libraries
// containing unavailable books remain protected from deletion.
func TestProtectUnavailableBookOwnership(t *testing.T) {
	db := newLibraryTestDB(t)

	book := testLibraryBook(
		"manga", "/test/manga", "missing.cbz",
	)

	mustSyncLibrary(t, db, "manga", []scanner.Book{book})

	if _, err := db.Exec(`
UPDATE books SET available = 0 WHERE id = ?
`, book.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
DELETE FROM libraries WHERE id = 'manga'
`); err == nil {
		t.Fatal("Deleted library containing unavailable books")
	}
}
