package database

import "testing"

// createBrowsableSeries creates a series with current
// metadata and a valid membership for browsing tests.
func createBrowsableSeries(
	t *testing.T,
) (*SeriesSummary, func()) {
	t.Helper()

	db, metadata := createSeriesContextTestBook(t)
	context := sampleSeriesContext(metadata.BookID)

	series := SeriesRecord{
		ID:        "browse-series",
		LibraryID: "default",
		Name:      "Batman",
		Publisher: "DC",
	}

	if err := SavePreparedMetadata(
		db, metadata, context, &series,
	); err != nil {
		t.Fatal(err)
	}

	result, err := ListSeries(db, "default", "", 48, 0)
	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 1 || len(result.Series) != 1 {
		t.Fatal("incorrect series count")
	}

	item := result.Series[0]

	if item.ID != series.ID ||
		item.Name != "Batman" ||
		item.Publisher != "DC" ||
		item.BookCount != 1 ||
		item.CoverBookID != metadata.BookID ||
		item.CompletedCount != 0 {
		t.Fatalf("incorrect series summary: %+v", item)
	}

	// Verify search, library filtering and pagination.
	for _, query := range []struct {
		library string
		search  string
		offset  int
		total   int
		count   int
	}{
		{"default", "BATMAN", 0, 1, 1},
		{"default", "Superman", 0, 0, 0},
		{"missing-library", "", 0, 0, 0},
		{"default", "", 1, 1, 0},
		{"", "", 0, 1, 1},
	} {
		page, err := ListSeries(
			db, query.library, query.search, 48, query.offset,
		)

		if err != nil {
			t.Fatal(err)
		}

		if page.Total != query.total ||
			len(page.Series) != query.count {
			t.Fatalf("incorrect filtered result: %+v", page)
		}
	}

	// Verify completed reading progress.
	_, err = db.Exec(`
INSERT INTO reading_progress (
    book_id, current_page, completed
)
VALUES (?, 12, 1)
`, metadata.BookID)

	if err != nil {
		t.Fatal(err)
	}

	result, err = ListSeries(db, "default", "", 48, 0)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Series) != 1 ||
		result.Series[0].CompletedCount != 1 {
		t.Fatal("completed reading progress missing")
	}

	// Verify changed archives invalidate browsing membership.
	_, err = db.Exec(`
UPDATE books
SET modified = modified + 1
WHERE id = ?
`, metadata.BookID)

	if err != nil {
		t.Fatal(err)
	}

	result, err = ListSeries(db, "default", "", 48, 0)

	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 0 || len(result.Series) != 0 {
		t.Fatal("stale membership was exposed")
	}

	return &item, func() {}
}

// TestSeriesBrowsing verifies current series summaries,
// filters, pagination, progress and stale membership exclusion.
func TestSeriesBrowsing(t *testing.T) {
	createBrowsableSeries(t)
}
