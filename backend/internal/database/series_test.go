package database

import (
	"database/sql"
	"errors"
	"testing"
)

// createSeriesMembershipTest creates current metadata,
// series context and a proposed series for membership tests.
func createSeriesMembershipTest(
	t *testing.T,
) (*sql.DB, BookMetadata, SeriesRecord) {
	t.Helper()

	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	if err := SaveMetadataWithContext(
		db, metadata, context,
	); err != nil {
		t.Fatal(err)
	}

	series := SeriesRecord{
		ID:        "test-series",
		LibraryID: "default",
		Name:      "The Transformers",
		Publisher: "IDW",
		StartYear: context.SeriesStartYear,
		RunVolume: context.RunVolume,
	}

	return db, metadata, series
}

// assignTestSeries assigns a book and fails the test
// if its membership cannot be persisted.
func assignTestSeries(
	t *testing.T,
	db *sql.DB,
	metadata BookMetadata,
	series SeriesRecord,
) {
	t.Helper()

	if err := AssignBookToSeries(
		db,
		series,
		metadata.BookID,
		metadata.SourceModified,
		metadata.SourceSize,
	); err != nil {
		t.Fatal(err)
	}
}

// TestSeriesMembershipAssignment verifies persistent
// series creation and book membership retrieval.
func TestSeriesMembershipAssignment(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.ID != series.ID ||
		actual.Name != series.Name ||
		actual.LibraryID != series.LibraryID ||
		actual.Publisher != series.Publisher {
		t.Fatalf("incorrect series: %+v", actual)
	}

	if actual.StartYear == nil ||
		*actual.StartYear != 2019 ||
		actual.RunVolume == nil ||
		*actual.RunVolume != 3 {
		t.Fatal("series run information was lost")
	}
}

// TestSeriesMembershipIdempotent verifies repeated
// assignments cannot create duplicate memberships.
func TestSeriesMembershipIdempotent(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)
	assignTestSeries(t, db, metadata, series)

	var count int

	err := db.QueryRow(`
SELECT COUNT(*) FROM series_books
WHERE book_id = ?
`, metadata.BookID).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("expected one membership, got %d", count)
	}
}

// TestSeriesMembershipReassignment verifies a book
// can be moved to a different primary series.
func TestSeriesMembershipReassignment(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	series.ID = "replacement-series"
	series.Name = "Corrected Series"

	assignTestSeries(t, db, metadata, series)

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.ID != "replacement-series" {
		t.Fatal("series reassignment failed")
	}
}

// TestSeriesMembershipStaleArchive verifies changed
// archives cannot retain visible outdated membership.
func TestSeriesMembershipStaleArchive(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	_, err := db.Exec(`
UPDATE books SET modified = 300
WHERE id = ?
`, metadata.BookID)

	if err != nil {
		t.Fatal(err)
	}

	_, err = GetBookSeries(db, metadata.BookID)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("stale membership returned: %v", err)
	}

	err = AssignBookToSeries(
		db, series, metadata.BookID,
		metadata.SourceModified,
		metadata.SourceSize,
	)

	if err == nil {
		t.Fatal("stale assignment was accepted")
	}
}

// TestSeriesMembershipUnavailable verifies missing
// archives are excluded from visible series membership.
func TestSeriesMembershipUnavailable(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	_, err := db.Exec(`
UPDATE books SET available = 0
WHERE id = ?
`, metadata.BookID)

	if err != nil {
		t.Fatal(err)
	}

	_, err = GetBookSeries(db, metadata.BookID)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unavailable membership returned: %v", err)
	}
}

// TestSeriesMembershipLibraryIsolation verifies books
// cannot be assigned to series in another library.
func TestSeriesMembershipLibraryIsolation(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	series.LibraryID = "another-library"

	err := AssignBookToSeries(
		db, series, metadata.BookID,
		metadata.SourceModified,
		metadata.SourceSize,
	)

	if err == nil {
		t.Fatal("cross-library assignment accepted")
	}

	var count int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM series",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("failed assignment created a series")
	}
}

// TestSeriesMembershipPublisherPreservation verifies
// missing publisher data does not erase existing values.
func TestSeriesMembershipPublisherPreservation(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	series.Publisher = ""

	assignTestSeries(t, db, metadata, series)

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil {
		t.Fatal(err)
	}

	if actual.Publisher != "IDW" {
		t.Fatal("existing publisher was erased")
	}
}

// TestSeriesMembershipCascade verifies deleting a book
// removes its series membership through foreign keys.
func TestSeriesMembershipCascade(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)

	assignTestSeries(t, db, metadata, series)

	_, err := db.Exec(
		"DELETE FROM books WHERE id = ?",
		metadata.BookID,
	)

	if err != nil {
		t.Fatal(err)
	}

	var count int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM series_books",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("orphaned membership remains")
	}
}
