package database

import (
	"database/sql"
	"errors"
	"testing"
)

// TestSavePreparedMetadata verifies metadata, context and
// series membership are committed in one transaction.
func TestSavePreparedMetadata(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	series := SeriesRecord{
		ID:        "prepared-series",
		LibraryID: "default",
		Name:      metadata.Series,
		StartYear: context.SeriesStartYear,
		RunVolume: context.RunVolume,
	}

	if err := SavePreparedMetadata(
		db, metadata, context, &series,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := GetBookMetadata(db, metadata.BookID); err != nil {
		t.Fatal(err)
	}

	if _, err := GetBookSeriesContext(db, metadata.BookID); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.ID != series.ID {
		t.Fatal("incorrect series membership")
	}
}

// TestPreparedMetadataRollback verifies failed series
// assignment rolls back metadata and context writes.
func TestPreparedMetadataRollback(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	series := SeriesRecord{
		ID:        "invalid-series",
		LibraryID: "wrong-library",
		Name:      metadata.Series,
	}

	if err := SavePreparedMetadata(
		db, metadata, context, &series,
	); err == nil {
		t.Fatal("invalid assignment was accepted")
	}

	_, err := GetBookMetadata(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("metadata rollback failed: %v", err)
	}

	_, err = GetBookSeriesContext(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("context rollback failed: %v", err)
	}
}

// TestPreparedMetadataPreserveExisting verifies a failed
// refresh preserves all previously committed information.
func TestPreparedMetadataPreserveExisting(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	context := sampleSeriesContext(metadata.BookID)

	metadata.Title = "Replacement Title"
	metadata.Series = "Replacement Series"

	invalid := series
	invalid.LibraryID = "wrong-library"

	if err := SavePreparedMetadata(
		db, metadata, context, &invalid,
	); err == nil {
		t.Fatal("invalid refresh was accepted")
	}

	saved, err := GetBookMetadata(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Title != "Test Comic" ||
		saved.Series != "The Transformers" {
		t.Fatal("existing metadata was overwritten")
	}

	if _, err := GetBookSeriesContext(db, metadata.BookID); err != nil {
		t.Fatal("existing context was lost:", err)
	}

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.ID != series.ID {
		t.Fatal("existing membership was overwritten")
	}
}

// TestPreparedMetadataUngrouped verifies books can become
// ungrouped without losing descriptive metadata.
func TestPreparedMetadataUngrouped(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	context := sampleSeriesContext(metadata.BookID)
	metadata.Series = ""
	context.NumberKind = ""

	if err := SavePreparedMetadata(
		db, metadata, context, nil,
	); err != nil {
		t.Fatal(err)
	}

	_, err := GetBookSeries(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("outdated membership retained: %v", err)
	}

	if _, err := GetBookMetadata(db, metadata.BookID); err != nil {
		t.Fatal("descriptive metadata was lost:", err)
	}

	if _, err := GetBookSeriesContext(db, metadata.BookID); err != nil {
		t.Fatal("series context was lost:", err)
	}
}

// TestPreparedMetadataStaleSource verifies outdated
// extraction results cannot be committed.
func TestPreparedMetadataStaleSource(t *testing.T) {
	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	metadata.SourceModified++

	if err := SavePreparedMetadata(
		db, metadata, context, nil,
	); err == nil {
		t.Fatal("stale metadata was accepted")
	}

	_, err := GetBookMetadata(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unexpected metadata persisted: %v", err)
	}
}
