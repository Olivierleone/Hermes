package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// newProgressTestDB creates a temporary initialized SQLite database with three fixture books and registers connection cleanup.
func newProgressTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
INSERT INTO books
(id, title, path, relative_path, format, size, modified, page_count)
VALUES
('book1', 'Test Comic', '/test/comic.cbz', 'comic.cbz', 'cbz', 1000, 1, 100),
('book2', 'Test Manga', '/test/manga.cbr', 'manga.cbr', 'cbr', 2000, 1, 200),
('book3', 'Unopened Comic', '/test/new.cbz', 'new.cbz', 'cbz', 3000, 1, 0)
`)

	if err != nil {
		t.Fatal(err)
	}

	return db
}

// TestDefaultProgress verifies missing progress defaults to page one and incomplete.
func TestDefaultProgress(t *testing.T) {
	db := newProgressTestDB(t)

	progress, err := GetProgress(db, "book1")

	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 1 || progress.Completed {
		t.Fatalf("Unexpected default progress: %+v", progress)
	}
}

// TestSaveAndResume verifies a saved page can be read back.
func TestSaveAndResume(t *testing.T) {
	db := newProgressTestDB(t)

	if err := SaveProgress(db, "book1", 42, false); err != nil {
		t.Fatal(err)
	}

	progress, err := GetProgress(db, "book1")
	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 42 || progress.Completed {
		t.Fatalf("Unexpected saved progress: %+v", progress)
	}
}

// TestUpdateProgress verifies later saves replace earlier positions, including backward navigation.
func TestUpdateProgress(t *testing.T) {
	db := newProgressTestDB(t)

	for _, page := range []int{10, 20, 30, 15} {
		if err := SaveProgress(db, "book1", page, false); err != nil {
			t.Fatal(err)
		}
	}

	progress, err := GetProgress(db, "book1")
	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 15 {
		t.Fatalf("Expected page 15, got %d", progress.CurrentPage)
	}
}

// TestInvalidPageNumbers verifies negative, zero and out-of-range pages are rejected.
func TestInvalidPageNumbers(t *testing.T) {
	db := newProgressTestDB(t)

	for _, page := range []int{-1, 0, 101} {
		if err := SaveProgress(db, "book1", page, false); err == nil {
			t.Fatalf("Accepted invalid page %d", page)
		}
	}
}

// TestMarkCompleted verifies completion records the known last page.
func TestMarkCompleted(t *testing.T) {
	db := newProgressTestDB(t)

	if err := MarkCompleted(db, "book1"); err != nil {
		t.Fatal(err)
	}

	progress, err := GetProgress(db, "book1")
	if err != nil {
		t.Fatal(err)
	}

	if !progress.Completed || progress.CurrentPage != 100 {
		t.Fatalf("Unexpected completion: %+v", progress)
	}
}

// TestCompleteUnopenedBook verifies books with unknown page counts can be completed.
func TestCompleteUnopenedBook(t *testing.T) {
	db := newProgressTestDB(t)

	if err := MarkCompleted(db, "book3"); err != nil {
		t.Fatal(err)
	}

	progress, err := GetProgress(db, "book3")
	if err != nil {
		t.Fatal(err)
	}

	if !progress.Completed {
		t.Fatal("Unopened book was not completed")
	}
}

// TestResetProgress verifies deleting progress restores default position and unread library state.
func TestResetProgress(t *testing.T) {
	db := newProgressTestDB(t)

	if err := SaveProgress(db, "book1", 50, false); err != nil {
		t.Fatal(err)
	}

	if err := ResetProgress(db, "book1"); err != nil {
		t.Fatal(err)
	}

	progress, err := GetProgress(db, "book1")
	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 1 || progress.Completed {
		t.Fatalf("Progress was not reset: %+v", progress)
	}

	book, err := GetBook(db, "book1")
	if err != nil {
		t.Fatal(err)
	}

	if book.CurrentPage != 0 {
		t.Fatal("Reset book still has saved progress")
	}
}

// TestContinueReading verifies incomplete reading history excludes completed books.
func TestContinueReading(t *testing.T) {
	db := newProgressTestDB(t)

	if err := SaveProgress(db, "book1", 42, false); err != nil {
		t.Fatal(err)
	}

	if err := MarkCompleted(db, "book2"); err != nil {
		t.Fatal(err)
	}

	books, err := ContinueReading(db, 12)
	if err != nil {
		t.Fatal(err)
	}

	if len(books) != 1 || books[0].ID != "book1" ||
		books[0].CurrentPage != 42 {
		t.Fatalf("Unexpected Continue Reading results: %+v", books)
	}
}

// TestReadingStatusFilters verifies reading, completed and unread filters select the intended fixtures.
func TestReadingStatusFilters(t *testing.T) {
	db := newProgressTestDB(t)

	if err := SaveProgress(db, "book1", 42, false); err != nil {
		t.Fatal(err)
	}

	if err := MarkCompleted(db, "book2"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		status string
		id     string
	}{
		{"reading", "book1"},
		{"completed", "book2"},
		{"unread", "book3"},
	}

	for _, test := range tests {
		t.Run(test.status, func(t *testing.T) {
			result, err := ListBooks(db, "", "", 48, 0, test.status)
			if err != nil {
				t.Fatal(err)
			}

			if result.Total != 1 ||
				len(result.Books) != 1 ||
				result.Books[0].ID != test.id {
				t.Fatalf("Incorrect filter results: %+v", result)
			}
		})
	}
}

// TestProgressIsolation verifies saving one book does not affect another.
func TestProgressIsolation(t *testing.T) {
	db := newProgressTestDB(t)

	if err := SaveProgress(db, "book1", 75, false); err != nil {
		t.Fatal(err)
	}

	progress, err := GetProgress(db, "book2")
	if err != nil {
		t.Fatal(err)
	}

	if progress.CurrentPage != 1 || progress.Completed {
		t.Fatal("Reading progress leaked between books")
	}
}
