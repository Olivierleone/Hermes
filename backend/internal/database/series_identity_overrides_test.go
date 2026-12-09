package database

import (
	"database/sql"
	"errors"
	"testing"
)

// identityOverrideFixture creates an isolated series
// without modifying any real collection.
func identityOverrideFixture(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Open(t.TempDir() + "/hermes.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`
INSERT INTO series (id, library_id, name)
VALUES ('test-series', ?, 'Example Series')
`, DefaultLibraryID)

	if err != nil {
		t.Fatal(err)
	}

	return db
}

// TestSeriesIdentityOverridePersistence verifies confirmed
// identities survive updates to automatically extracted fields.
func TestSeriesIdentityOverridePersistence(t *testing.T) {
	db := identityOverrideFixture(t)

	input := SeriesIdentityOverride{
		SeriesID:  "test-series",
		Publisher: "Example Publisher",
		StartYear: 1977,
		Evidence:  "Confirmed test fixture",
	}

	if err := SaveSeriesIdentityOverride(db, input); err != nil {
		t.Fatal(err)
	}

	_, err := db.Exec(`
UPDATE series
SET start_year = NULL, publisher = ''
WHERE id = 'test-series'
`)
	if err != nil {
		t.Fatal(err)
	}

	result, err := GetSeriesIdentityOverride(db, input.SeriesID)
	if err != nil {
		t.Fatal(err)
	}

	if result.StartYear != input.StartYear ||
		result.Publisher != input.Publisher ||
		result.Evidence != input.Evidence {
		t.Fatal("Confirmed identity was lost")
	}
}

// TestSeriesIdentityOverrideReset verifies removal of
// confirmed information preserves the original series.
func TestSeriesIdentityOverrideReset(t *testing.T) {
	db := identityOverrideFixture(t)

	err := SaveSeriesIdentityOverride(db, SeriesIdentityOverride{
		SeriesID:  "test-series",
		StartYear: 1977,
		Evidence:  "Test confirmation",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := ResetSeriesIdentityOverride(db, "test-series"); err != nil {
		t.Fatal(err)
	}

	_, err = GetSeriesIdentityOverride(db, "test-series")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Expected missing override, got %v", err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM series WHERE id = 'test-series'
`).Scan(&count)

	if err != nil || count != 1 {
		t.Fatal("Original series was removed")
	}
}

// TestSeriesIdentityOverrideInvalidation verifies identity
// changes invalidate catalog and chronology snapshots.
func TestSeriesIdentityOverrideInvalidation(t *testing.T) {
	db := identityOverrideFixture(t)

	input := SeriesIdentityOverride{
		SeriesID:  "test-series",
		StartYear: 1977,
		Evidence:  "Test confirmation",
	}

	operations := []struct {
		name string
		run  func() error
	}{
		{"Insert", func() error {
			return SaveSeriesIdentityOverride(db, input)
		}},
		{"Update", func() error {
			input.StartYear = 1978
			return SaveSeriesIdentityOverride(db, input)
		}},
		{"Delete", func() error {
			return ResetSeriesIdentityOverride(db, input.SeriesID)
		}},
	}

	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			_, err := db.Exec(`
UPDATE catalog_matching_state SET dirty = 0;
UPDATE chronology_matching_state SET dirty = 0;
`)
			if err != nil {
				t.Fatal(err)
			}

			if err := operation.run(); err != nil {
				t.Fatal(err)
			}

			var catalog, chronology bool

			err = db.QueryRow(`
SELECT
    (SELECT dirty FROM catalog_matching_state WHERE id = 1),
    (SELECT dirty FROM chronology_matching_state WHERE id = 1)
`).Scan(&catalog, &chronology)

			if err != nil || !catalog || !chronology {
				t.Fatal("Matching snapshots were not invalidated")
			}
		})
	}
}

// TestSeriesIdentityOverrideValidation rejects invalid
// years and unsupported confirmations.
func TestSeriesIdentityOverrideValidation(t *testing.T) {
	end := 1970

	inputs := []SeriesIdentityOverride{
		{},
		{
			SeriesID:  "test",
			StartYear: 0,
			Evidence:  "Test",
		},
		{
			SeriesID:  "test",
			StartYear: 1977,
			EndYear:   &end,
			Evidence:  "Test",
		},
		{
			SeriesID:  "test",
			StartYear: 1977,
			Evidence:  "",
		},
	}

	for _, input := range inputs {
		if ValidateSeriesIdentityOverride(input) == nil {
			t.Fatalf("Invalid identity accepted: %+v", input)
		}
	}
}

// TestSeriesIdentityOverrideUnknownSeries prevents
// confirmations from referencing nonexistent series.
func TestSeriesIdentityOverrideUnknownSeries(t *testing.T) {
	db := identityOverrideFixture(t)

	err := SaveSeriesIdentityOverride(db, SeriesIdentityOverride{
		SeriesID:  "nonexistent",
		StartYear: 1977,
		Evidence:  "Test confirmation",
	})

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Unexpected error: %v", err)
	}
}
