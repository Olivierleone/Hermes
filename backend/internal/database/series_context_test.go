package database

import (
	"database/sql"
	"errors"
	"testing"
)

// sampleSeriesContext creates representative series-run
// information for metadata persistence tests.
func sampleSeriesContext(bookID string) BookSeriesContext {
	start := 2019
	end := 2022
	run := 3

	return BookSeriesContext{
		BookID:          bookID,
		NumberKind:      "issue",
		FolderName:      "The Transformers v3 (2019-2022)",
		FolderPath:      "IDW/The Transformers v3 (2019-2022)",
		SeriesStartYear: &start,
		SeriesEndYear:   &end,
		RunVolume:       &run,
		Warnings:        []string{"Test warning"},
	}
}

// createSeriesContextTestBook creates an isolated database
// with a current source archive record.
func createSeriesContextTestBook(
	t *testing.T,
) (*sql.DB, BookMetadata) {
	t.Helper()

	db, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
INSERT INTO books (
    id, title, path, relative_path,
    format, size, modified
)
VALUES (
    'series-test', 'Test Comic', 'test.cbz',
    'test.cbz', 'cbz', 1024, 200
)
`)
	if err != nil {
		t.Fatal(err)
	}

	return db, BookMetadata{
		BookID:         "series-test",
		Title:          "Test Comic",
		Series:         "The Transformers",
		Number:         "27",
		Source:         MetadataSourceFilename,
		SourceModified: 200,
		SourceSize:     1024,
	}
}

// TestSaveMetadataWithContext verifies both records
// are committed and retrieved successfully.
func TestSaveMetadataWithContext(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	saved, err := GetBookMetadata(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Series != metadata.Series ||
		saved.Number != metadata.Number {
		t.Fatal("descriptive metadata was not preserved")
	}

	actual, err := GetBookSeriesContext(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.NumberKind != "issue" ||
		actual.SeriesStartYear == nil ||
		*actual.SeriesStartYear != 2019 ||
		actual.SeriesEndYear == nil ||
		*actual.SeriesEndYear != 2022 ||
		actual.RunVolume == nil ||
		*actual.RunVolume != 3 {
		t.Fatalf("incorrect context: %+v", actual)
	}

	if actual.FolderPath != context.FolderPath ||
		actual.FolderName != context.FolderName {
		t.Fatal("folder information was lost")
	}

	if len(actual.Warnings) != 1 ||
		actual.Warnings[0] != "Test warning" {
		t.Fatal("warnings were not preserved")
	}
}

// TestSeriesContextRollback verifies invalid context
// prevents descriptive metadata from being committed.
func TestSeriesContextRollback(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)
	context.NumberKind = "invalid"

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err == nil {
		t.Fatal("invalid context was accepted")
	}

	_, err := GetBookMetadata(db, metadata.BookID)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("metadata rollback failed: %v", err)
	}
}

// TestSeriesContextPreserveExisting verifies a failed
// update does not overwrite previously committed metadata.
func TestSeriesContextPreserveExisting(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	metadata.Title = "Incorrect Replacement"
	context.NumberKind = "invalid"

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err == nil {
		t.Fatal("invalid update was accepted")
	}

	saved, err := GetBookMetadata(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Title != "Test Comic" {
		t.Fatal("previous metadata was overwritten")
	}

	actual, err := GetBookSeriesContext(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.NumberKind != "issue" {
		t.Fatal("previous context was overwritten")
	}
}

// TestSeriesContextStaleSource verifies changed archives
// invalidate metadata and context until refreshed.
func TestSeriesContextStaleSource(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	_, err := db.Exec(`
UPDATE books
SET modified = 300
WHERE id = 'series-test'
`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = GetBookSeriesContext(db, metadata.BookID)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("stale context was returned: %v", err)
	}

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err == nil {
		t.Fatal("stale extraction was accepted")
	}

	metadata.SourceModified = 300

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := GetBookSeriesContext(
		db, metadata.BookID,
	); err != nil {
		t.Fatal("refreshed context unavailable:", err)
	}
}

// TestSeriesContextMismatchedIDs verifies metadata and
// context cannot be accidentally assigned to different books.
func TestSeriesContextMismatchedIDs(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext("different-book")

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err == nil {
		t.Fatal("mismatched book IDs were accepted")
	}
}

// TestSeriesContextEmptyWarnings verifies missing warnings
// are persisted as an empty list instead of null.
func TestSeriesContextEmptyWarnings(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)
	context.Warnings = nil

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookSeriesContext(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.Warnings == nil ||
		len(actual.Warnings) != 0 {
		t.Fatal("expected an empty warning list")
	}
}
