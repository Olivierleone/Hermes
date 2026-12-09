package database

import (
	"database/sql"
	"errors"
	"testing"
)

// TestSeriesInvalidationMetadata verifies changes to
// grouping metadata invalidate existing membership.
func TestSeriesInvalidationMetadata(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	metadata.Series = "Corrected Series"

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	_, err := GetBookSeries(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("outdated membership retained: %v", err)
	}

	_, err = GetBookSeriesContext(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("outdated context retained: %v", err)
	}
}

// TestSeriesInvalidationContext verifies changing a
// series-run hint invalidates existing membership.
func TestSeriesInvalidationContext(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	context := sampleSeriesContext(metadata.BookID)

	year := 2023
	end := 2025

	context.SeriesStartYear = &year
	context.SeriesEndYear = &end

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	_, err := GetBookSeries(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("outdated membership retained: %v", err)
	}
}

// TestSeriesInvalidationDescriptiveUpdate verifies
// unrelated descriptive changes preserve membership.
func TestSeriesInvalidationDescriptiveUpdate(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	metadata.Summary = "Updated description"
	metadata.Writer = "Updated writer"

	if err := SaveBookMetadata(db, metadata); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.ID != series.ID {
		t.Fatal("descriptive update changed membership")
	}
}

// TestSeriesInvalidationIdenticalSave verifies unchanged
// metadata can be saved without removing membership.
func TestSeriesInvalidationIdenticalSave(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	context := sampleSeriesContext(metadata.BookID)

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.ID != series.ID {
		t.Fatal("identical metadata invalidated membership")
	}
}

// TestSeriesInvalidationContextDeletion verifies removing
// series context also removes associated membership.
func TestSeriesInvalidationContextDeletion(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	_, err := db.Exec(`
DELETE FROM book_series_context
WHERE book_id = ?
`, metadata.BookID)

	if err != nil {
		t.Fatal(err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM series_books
WHERE book_id = ?
`, metadata.BookID).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("membership survived context deletion")
	}
}
