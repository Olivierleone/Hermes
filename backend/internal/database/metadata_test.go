package database

import (
	"database/sql"
	"errors"
	"testing"
)

// sampleBookMetadata creates representative extracted metadata
// matching the isolated metadata test archive.
func sampleBookMetadata() BookMetadata {
	volume := 2
	year := 2024

	return BookMetadata{
		BookID:         "metadata-test",
		Title:          "The Beginning",
		Series:         "Spider-Man",
		Number:         "1A",
		Volume:         &volume,
		Year:           &year,
		Publisher:      "Marvel",
		Writer:         "Test Writer",
		Genre:          "Superhero",
		Characters:     "Spider-Man, Venom",
		Language:       "en",
		Source:         MetadataSourceComicInfo,
		SourceModified: 200,
		SourceSize:     1024,
	}
}

// TestMetadataSaveAndRetrieve verifies that extracted
// metadata survives a complete database round trip.
func TestMetadataSaveAndRetrieve(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	expected := sampleBookMetadata()

	if err := SaveBookMetadata(db, expected); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookMetadata(db, expected.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.Title != expected.Title ||
		actual.Series != expected.Series ||
		actual.Number != expected.Number ||
		actual.Publisher != expected.Publisher ||
		actual.Writer != expected.Writer ||
		actual.Genre != expected.Genre ||
		actual.Characters != expected.Characters ||
		actual.Language != expected.Language ||
		actual.Source != expected.Source {
		t.Fatalf("metadata mismatch: %+v", actual)
	}

	if actual.Year == nil || *actual.Year != 2024 {
		t.Fatal("publication year was not preserved")
	}

	if actual.Volume == nil || *actual.Volume != 2 {
		t.Fatal("volume was not preserved")
	}

	if actual.Month != nil || actual.Day != nil {
		t.Fatal("unknown publication dates must remain nil")
	}
}

// TestMetadataRefresh verifies that repeated extraction
// updates metadata without creating duplicate records.
func TestMetadataRefresh(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	metadata := sampleBookMetadata()

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	metadata.Title = "Updated Title"
	metadata.Year = nil

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookMetadata(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.Title != "Updated Title" || actual.Year != nil {
		t.Fatal("metadata refresh failed")
	}

	var count int

	if err := db.QueryRow(`
SELECT COUNT(*) FROM book_metadata
`).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("duplicate metadata records created")
	}
}

// TestMetadataCurrentIdentity verifies that metadata
// becomes outdated when its source archive changes.
func TestMetadataCurrentIdentity(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	metadata := sampleBookMetadata()

	current, err := HasCurrentMetadata(db, metadata.BookID)
	if err != nil || current {
		t.Fatalf("unexpected initial metadata state: %v", err)
	}

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	current, err = HasCurrentMetadata(db, metadata.BookID)
	if err != nil || !current {
		t.Fatalf("expected current metadata: %v", err)
	}

	if _, err := db.Exec(`
UPDATE books SET modified = 300
WHERE id = 'metadata-test'
`); err != nil {
		t.Fatal(err)
	}

	current, err = HasCurrentMetadata(db, metadata.BookID)
	if err != nil || current {
		t.Fatalf("outdated metadata treated as current: %v", err)
	}

	_, err = GetBookMetadata(db, metadata.BookID)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected outdated metadata rejection: %v", err)
	}

	if err := SaveBookMetadata(db, metadata); err == nil {
		t.Fatal("stale extraction result was accepted")
	}

	metadata.SourceModified = 300

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	current, err = HasCurrentMetadata(db, metadata.BookID)
	if err != nil || !current {
		t.Fatalf("refreshed metadata not recognized: %v", err)
	}
}

// TestMetadataUnavailableBook verifies missing archives
// retain their metadata without exposing stale results.
func TestMetadataUnavailableBook(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	metadata := sampleBookMetadata()

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
UPDATE books SET available = 0
WHERE id = 'metadata-test'
`); err != nil {
		t.Fatal(err)
	}

	current, err := HasCurrentMetadata(db, metadata.BookID)
	if err != nil || current {
		t.Fatal("unavailable metadata treated as current")
	}

	if err := SaveBookMetadata(db, metadata); err == nil {
		t.Fatal("unavailable archive accepted")
	}

	_, err = GetBookMetadata(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unavailable metadata was exposed: %v", err)
	}

	if _, err := db.Exec(`
UPDATE books SET available = 1
WHERE id = 'metadata-test'
`); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookMetadata(db, metadata.BookID)
	if err != nil || actual.Title != metadata.Title {
		t.Fatal("metadata was not retained after restoration")
	}
}

// TestMetadataRejectsChangedSize verifies extraction
// cannot publish metadata for a replaced archive.
func TestMetadataRejectsChangedSize(t *testing.T) {
	db := openMetadataTestDB(t)
	insertMetadataTestBook(t, db)

	metadata := sampleBookMetadata()
	metadata.SourceSize = 2048

	if err := SaveBookMetadata(db, metadata); err == nil {
		t.Fatal("incorrect archive size was accepted")
	}
}
