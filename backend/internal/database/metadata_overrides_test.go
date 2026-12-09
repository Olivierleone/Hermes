package database

import "testing"

// TestMetadataOverrideLifecycle verifies persistent manual
// corrections, individual field resets and extraction isolation.
func TestMetadataOverrideLifecycle(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	id := metadata.BookID

	title := "Veil Vol. 7"
	series := "Veil"
	number := "7"
	kind := "volume"
	year := 2026

	overrides := MetadataOverrides{
		BookID:     id,
		Title:      &title,
		Series:     &series,
		Number:     &number,
		NumberKind: &kind,
		Year:       &year,
	}

	if err := SaveMetadataOverrides(db, overrides); err != nil {
		t.Fatal(err)
	}

	saved, err := GetMetadataOverrides(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Title == nil || *saved.Title != title {
		t.Fatal("manual title not saved")
	}

	if saved.NumberKind == nil || *saved.NumberKind != kind {
		t.Fatal("numbering type not saved")
	}

	if saved.Year == nil || *saved.Year != year {
		t.Fatal("publication year not saved")
	}

	// Automatic extraction must not replace manual corrections.
	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	saved, err = GetMetadataOverrides(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Title == nil || *saved.Title != title {
		t.Fatal("automatic extraction removed manual title")
	}

	// Reset one field while retaining other corrections.
	overrides.Title = nil

	if err := SaveMetadataOverrides(db, overrides); err != nil {
		t.Fatal(err)
	}

	saved, err = GetMetadataOverrides(db, id)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Title != nil {
		t.Fatal("individual field reset failed")
	}

	if saved.Series == nil || *saved.Series != series {
		t.Fatal("other manual corrections were lost")
	}

	// Reset all manual corrections.
	if err := ResetMetadataOverrides(db, id); err != nil {
		t.Fatal(err)
	}

	// Extracted metadata must remain available.
	if _, err := GetBookMetadata(db, id); err != nil {
		t.Fatal(err)
	}
}

// TestInvalidMetadataOverrides verifies invalid values
// are rejected before reaching the database.
func TestInvalidMetadataOverrides(t *testing.T) {
	year := 10000
	kind := "invalid"
	volume := -1
	title := ""

	cases := []MetadataOverrides{
		{},
		{BookID: "test", Year: &year},
		{BookID: "test", NumberKind: &kind},
		{BookID: "test", Volume: &volume},
		{BookID: "test", Title: &title},
	}

	for _, input := range cases {
		if ValidateMetadataOverrides(input) == nil {
			t.Fatalf("accepted invalid metadata: %+v", input)
		}
	}
}
