package database

import "testing"

// TestPersistentCompletion verifies that ordinary progress
// updates cannot undo completion and that explicit reset works.
func TestPersistentCompletion(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	id := metadata.BookID

	if err := UpdatePageCount(db, id, 100); err != nil {
		t.Fatal(err)
	}

	if err := SaveProgress(db, id, 50, false); err != nil {
		t.Fatal(err)
	}

	progress, err := GetProgress(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if progress.Completed {
		t.Fatal("book completed prematurely")
	}

	if err := SaveProgress(db, id, 100, true); err != nil {
		t.Fatal(err)
	}

	// Rereading must not remove completion.
	if err := SaveProgress(db, id, 10, false); err != nil {
		t.Fatal(err)
	}

	progress, err = GetProgress(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if !progress.Completed || progress.CurrentPage != 10 {
		t.Fatal("completion was not preserved")
	}

	// Explicitly marking unread must reset completion.
	if err := ResetProgress(db, id); err != nil {
		t.Fatal(err)
	}

	progress, err = GetProgress(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if progress.Completed || progress.CurrentPage != 1 {
		t.Fatal("progress reset failed")
	}
}
