package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// openMetadataTestDB creates an isolated database
// with all current Hermes migrations applied.
func openMetadataTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Open(filepath.Join(t.TempDir(), "hermes.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	return db
}

// insertMetadataTestBook creates an archive record
// without requiring a physical comic file.
func insertMetadataTestBook(t *testing.T, db *sql.DB) {
	t.Helper()

	_, err := db.Exec(`
INSERT INTO books (
    id, title, path, relative_path,
    format, size, modified, library_id
)
VALUES (
    'metadata-test', 'Test Comic', 'comic.cbz',
    'comic.cbz', 'cbz', 1024, 200, 'default'
)
`)

	if err != nil {
		t.Fatal(err)
	}
}

// TestMetadataMigration verifies that the metadata
// schema is initialized and can be migrated repeatedly.
func TestMetadataMigration(t *testing.T) {
	db := openMetadataTestDB(t)

	for i := 0; i < 3; i++ {
		if err := migrateBookMetadata(db); err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err := db.QueryRow(`
SELECT COUNT(*) FROM sqlite_master
WHERE type = 'table' AND name = 'book_metadata'
`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("metadata table missing")
	}
}

// TestMetadataPreservesExistingBooks verifies that
// metadata migrations retain books and reading progress.
func TestMetadataPreservesExistingBooks(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	_, err := db.Exec(`
INSERT INTO reading_progress (
    book_id, current_page, completed
)
VALUES ('metadata-test', 25, 0)
`)

	if err != nil {
		t.Fatal(err)
	}

	if err := migrateBookMetadata(db); err != nil {
		t.Fatal(err)
	}

	book, err := GetBook(db, "metadata-test")
	if err != nil {
		t.Fatal(err)
	}

	if book.Title != "Test Comic" || book.CurrentPage != 25 {
		t.Fatal("existing book or reading progress changed")
	}
}

// TestMetadataUnknownDates verifies that missing dates
// remain unknown and issue numbers support non-integer values.
func TestMetadataUnknownDates(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	_, err := db.Exec(`
INSERT INTO book_metadata (
    book_id, series, number,
    source_modified, source_size
)
VALUES ('metadata-test', 'Spider-Man', '1A', 200, 1024)
`)

	if err != nil {
		t.Fatal(err)
	}

	var number string
	var year sql.NullInt64

	err = db.QueryRow(`
SELECT number, year FROM book_metadata
WHERE book_id = 'metadata-test'
`).Scan(&number, &year)

	if err != nil {
		t.Fatal(err)
	}

	if number != "1A" || year.Valid {
		t.Fatal("metadata values were not preserved")
	}
}

// TestMetadataRejectsUnknownBook verifies that orphaned
// metadata records cannot be inserted.
func TestMetadataRejectsUnknownBook(t *testing.T) {
	db := openMetadataTestDB(t)

	_, err := db.Exec(`
INSERT INTO book_metadata (
    book_id, source_modified, source_size
)
VALUES ('unknown-book', 200, 1024)
`)

	if err == nil {
		t.Fatal("orphaned metadata was accepted")
	}
}

// TestMetadataCascadeDelete verifies that permanently
// deleted books do not leave orphaned metadata records.
func TestMetadataCascadeDelete(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	_, err := db.Exec(`
INSERT INTO book_metadata (
    book_id, source_modified, source_size
)
VALUES ('metadata-test', 200, 1024)
`)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
DELETE FROM books WHERE id = 'metadata-test'
`); err != nil {
		t.Fatal(err)
	}

	var count int

	if err := db.QueryRow(`
SELECT COUNT(*) FROM book_metadata
`).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("orphaned metadata remained")
	}
}

// TestMetadataRejectsInvalidSource verifies that metadata
// provenance is restricted to supported extraction methods.
func TestMetadataRejectsInvalidSource(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	_, err := db.Exec(`
INSERT INTO book_metadata (
    book_id, source, source_modified, source_size
)
VALUES ('metadata-test', 'invalid', 200, 1024)
`)

	if err == nil {
		t.Fatal("invalid metadata source was accepted")
	}
}
