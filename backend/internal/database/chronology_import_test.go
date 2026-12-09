package database

import (
	"errors"
	"testing"
)

// chronologyImportFixture creates synthetic chronology
// data for persistence tests, not real fictional history.
func chronologyImportFixture() ChronologyImportInput {
	start := -19
	year := 2020

	return ChronologyImportInput{
		ContinuityID: "star-wars-canon",
		Source: ChronologyImportSource{
			ID:        "test-source",
			Name:      "Synthetic test dataset",
			Reference: "test-fixture",
			Version:   "1",
			Kind:      "curated",
		},
		Items: []ChronologyImportItem{
			{
				Key:   "fixture-1",
				Title: "Example Comic",
				Comic: ComicReference{
					Series:          "Example Series",
					Number:          "1",
					NumberKind:      "issue",
					StartYear:       &year,
					PublicationYear: &year,
				},
				FictionalStartYear: &start,
				DateLabel:          "19 BBY",
				Precision:          "exact",
				Confidence:         "supported",
			},
		},
	}
}

// TestChronologyImportMissing verifies documented comics
// remain present without a corresponding local archive.
func TestChronologyImportMissing(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	input := chronologyImportFixture()

	result, err := ImportChronology(db, input)

	if err != nil {
		t.Fatal(err)
	}

	if result.Imported != 1 ||
		result.Missing != 1 ||
		result.Matched != 0 {
		t.Fatalf("Unexpected result: %+v", result)
	}

	var fictionalYear, publicationYear int
	var missing bool

	err = db.QueryRow(`
SELECT
    fictional_start_year,
    publication_year,
    book_id IS NULL
FROM chronology_placements
`).Scan(
		&fictionalYear,
		&publicationYear,
		&missing,
	)

	if err != nil {
		t.Fatal(err)
	}

	if fictionalYear != -19 ||
		publicationYear != 2020 ||
		!missing {
		t.Fatal("Chronology date separation failed")
	}
}

// TestChronologyImportIdempotent verifies that repeating
// an import does not duplicate chronology placements.
func TestChronologyImportIdempotent(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	input := chronologyImportFixture()

	for i := 0; i < 2; i++ {
		if _, err := ImportChronology(db, input); err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM chronology_placements
`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("Duplicate placements: %d", count)
	}
}

// TestChronologyImportDuplicateKey verifies duplicate
// source item identities are rejected before mutation.
func TestChronologyImportDuplicateKey(t *testing.T) {
	input := chronologyImportFixture()

	input.Items = append(input.Items, input.Items[0])

	if !errors.Is(
		validateChronologyImport(input),
		ErrInvalidChronologyImport,
	) {
		t.Fatal("Duplicate source key accepted")
	}
}

// TestChronologyImportRollback verifies an invalid era
// cannot partially publish an imported chronology.
func TestChronologyImportRollback(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	input := chronologyImportFixture()

	invalid := input.Items[0]
	invalid.Key = "fixture-invalid"
	invalid.EraID = "nonexistent-era"

	input.Items = append(input.Items, invalid)

	if _, err := ImportChronology(db, input); err == nil {
		t.Fatal("Invalid era accepted")
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM chronology_placements
`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("Failed import left partial placements")
	}
}

// TestChronologyCandidateIndex verifies candidate grouping
// preserves normalized issue matching and run isolation.
func TestChronologyCandidateIndex(t *testing.T) {
	year := 2016

	candidates := []ComicMatchCandidate{
		{
			BookID:     "correct",
			Series:     "Batman",
			Number:     "001",
			NumberKind: "issue",
			StartYear:  &year,
		},
		{
			BookID:     "variant",
			Series:     "Batman",
			Number:     "1A",
			NumberKind: "issue",
			StartYear:  &year,
		},
		{
			BookID:     "unrelated",
			Series:     "Superman",
			Number:     "1",
			NumberKind: "issue",
			StartYear:  &year,
		},
	}

	index := indexChronologyCandidates(candidates)

	reference := ComicReference{
		Series:     "BATMAN",
		Number:     "1",
		NumberKind: "issue",
		StartYear:  &year,
	}

	bucket := index[chronologyCandidateKey(
		reference.Series,
		reference.Number,
	)]

	if len(bucket) != 1 {
		t.Fatalf("Unexpected candidate bucket: %+v", bucket)
	}

	result := MatchComicCandidates(reference, bucket)

	if result.Status != "matched" ||
		result.BookID != "correct" {
		t.Fatalf("Unexpected comic match: %+v", result)
	}
}
