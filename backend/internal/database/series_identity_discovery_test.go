package database

import (
	"fmt"
	"testing"
)

// TestSeriesIdentityDiscovery verifies candidate ranking,
// deduplication and preservation of unconfirmed metadata.
func TestSeriesIdentityDiscovery(t *testing.T) {
	db, metadata, series := createSeriesMembershipTest(t)
	context := sampleSeriesContext(metadata.BookID)

	metadata.Series = "Example Comic"
	metadata.Publisher = ""
	metadata.Year = nil

	context.SeriesStartYear = nil
	context.SeriesEndYear = nil
	context.RunVolume = nil
	context.NumberKind = "issue"

	series.Name = metadata.Series
	series.Publisher = ""
	series.StartYear = nil
	series.RunVolume = nil

	for i := 1; i <= 4; i++ {
		id := fmt.Sprintf("discovery-book-%d", i)

		_, err := db.Exec(`
INSERT INTO books (
    id, title, path, relative_path,
    format, size, modified, library_id
)
VALUES (?, ?, ?, ?, 'cbz', ?, ?, 'default')
`, id, id, id+".cbz", id+".cbz",
			metadata.SourceSize, metadata.SourceModified)

		if err != nil {
			t.Fatal(err)
		}

		metadata.BookID = id
		metadata.Number = fmt.Sprint(i)
		context.BookID = id

		if err := SavePreparedMetadata(
			db, metadata, context, &series,
		); err != nil {
			t.Fatal(err)
		}
	}

	entries := make([]CBLImportEntry, 0)

	for _, run := range []struct {
		year  int
		count int
	}{
		{1977, 4},
		{2015, 2},
	} {
		year := run.year

		for i := 1; i <= run.count; i++ {
			entry := CBLImportEntry{
				Comic: ComicReference{
					Series:     "Example Comic",
					Number:     fmt.Sprint(i),
					NumberKind: "unknown",
					StartYear:  &year,
				},
			}

			// Duplicate references must not inflate coverage.
			entries = append(entries, entry, entry)
		}
	}

	_, err := IndexCatalog(
		db,
		CatalogSource{
			ID:        "discovery-test",
			Name:      "Discovery fixture",
			Reference: "test-fixture",
			Version:   "1",
		},
		func(yield func(CatalogReadingList) error) error {
			return yield(CatalogReadingList{
				Path:    "fixture.cbl",
				Name:    "Fixture",
				Entries: entries,
			})
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := DiscoverSeriesIdentityCandidates(
		db, series.ID,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 2 {
		t.Fatalf("Expected two candidates, got %+v", result)
	}

	if result[0].StartYear != 1977 ||
		result[0].OwnedIssues != 4 ||
		result[0].MatchedIssues != 4 ||
		result[0].Coverage != 1 {
		t.Fatalf("Incorrect first candidate: %+v", result[0])
	}

	if result[1].StartYear != 2015 ||
		result[1].MatchedIssues != 2 ||
		result[1].Coverage != 0.5 {
		t.Fatalf("Incorrect second candidate: %+v", result[1])
	}

	var count int

	if err := db.QueryRow(`
SELECT COUNT(*) FROM series_identity_overrides
`).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("Discovery modified confirmed identities")
	}
}

// TestSeriesIdentityDiscoveryEmpty verifies an unknown
// series returns an empty candidate collection.
func TestSeriesIdentityDiscoveryEmpty(t *testing.T) {
	db := identityOverrideFixture(t)

	result, err := DiscoverSeriesIdentityCandidates(
		db, "unknown-series",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 0 {
		t.Fatal("Unexpected identity candidates")
	}
}
