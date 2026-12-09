package database

import "testing"

// TestBookDisplayTitle verifies consistent metadata-based
// titles without modifying the original stored filename.
func TestBookDisplayTitle(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)

	context := sampleSeriesContext(metadata.BookID)

	metadata.Series = "Bleach"
	metadata.Number = "1"
	metadata.Title = "Bleach Volume One"
	context.NumberKind = "volume"

	if err := SavePreparedMetadata(
		db, metadata, context, nil,
	); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		kind string
		want string
	}{
		{"volume", "Bleach Vol. 1"},
		{"chapter", "Bleach Ch. 1"},
		{"issue", "Bleach #1"},
		{"", "Bleach Volume One"},
	}

	for _, test := range tests {
		context.NumberKind = test.kind

		if err := SavePreparedMetadata(
			db, metadata, context, nil,
		); err != nil {
			t.Fatal(err)
		}

		book, err := GetBook(db, metadata.BookID)
		if err != nil {
			t.Fatal(err)
		}

		if book.Title != test.want {
			t.Fatalf(
				"expected %q, got %q",
				test.want, book.Title,
			)
		}
	}

	// Search must support the cleaned metadata title.
	result, err := ListBooks(
		db, "Bleach Volume One", "", 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 1 {
		t.Fatal("metadata title search failed")
	}

	// The original title must remain stored unchanged.
	var original string

	err = db.QueryRow(
		"SELECT title FROM books WHERE id = ?",
		metadata.BookID,
	).Scan(&original)

	if err != nil {
		t.Fatal(err)
	}

	// Changing the source identity invalidates extracted metadata.
	_, err = db.Exec(
		"UPDATE books SET modified = modified + 1 WHERE id = ?",
		metadata.BookID,
	)

	if err != nil {
		t.Fatal(err)
	}

	book, err := GetBook(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if book.Title != original {
		t.Fatal("stale metadata did not fall back")
	}
}
