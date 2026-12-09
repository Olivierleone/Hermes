package database

import "testing"

// TestManualDisplayTitle verifies manual title priority,
// search integration and restoration of automatic titles.
func TestManualDisplayTitle(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	id := metadata.BookID

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	original, err := GetBook(db, id)
	if err != nil {
		t.Fatal(err)
	}

	title := "Custom Metadata Test Title"

	if err := SaveMetadataOverrides(db, MetadataOverrides{
		BookID: id,
		Title:  &title,
	}); err != nil {
		t.Fatal(err)
	}

	book, err := GetBook(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if book.Title != title {
		t.Fatalf("expected %q, got %q", title, book.Title)
	}

	result, err := ListBooks(db, title, "", 100, 0)
	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 1 || result.Books[0].ID != id {
		t.Fatal("manual title not searchable")
	}

	if err := ResetMetadataOverrides(db, id); err != nil {
		t.Fatal(err)
	}

	book, err = GetBook(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if book.Title != original.Title {
		t.Fatal("automatic title was not restored")
	}
}
