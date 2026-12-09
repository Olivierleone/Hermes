package metadata

import "testing"

// TestParseFilename verifies numbering conventions found
// in comic and manga archive collections.
func TestParseFilename(t *testing.T) {
	tests := []struct {
		filename string
		series   string
		number   string
		kind     NumberKind
		year     int
	}{
		{
			"Naruto (CM) v30.cbz",
			"Naruto", "30", NumberKindVolume, 0,
		},
		{
			"Bleach v28 (2009) (Digital) (Empire).cbz",
			"Bleach", "28", NumberKindVolume, 2009,
		},
		{
			"Toriko v07 (2011).cbz",
			"Toriko", "7", NumberKindVolume, 2011,
		},
		{
			"Feng Shen Ji III - c057 [Easy Going Scans].cbz",
			"Feng Shen Ji III", "57", NumberKindChapter, 0,
		},
		{
			"Feng Shen Ji II - c057.cbz",
			"Feng Shen Ji II", "57", NumberKindChapter, 0,
		},
		{
			"Transformers (UK) #010.cbr",
			"Transformers (UK)", "10", NumberKindIssue, 0,
		},
		{
			"Transformers 078 (1991).cbr",
			"Transformers", "78", NumberKindIssue, 1991,
		},
		{
			"The Transformers 028 (2026).cbz",
			"The Transformers", "28", NumberKindIssue, 2026,
		},
		{
			"Batman Annual 001.cbz",
			"Batman", "1", NumberKindAnnual, 0,
		},
		{
			"Veil - Vol.004 - We Need More Yankiis.cbz",
			"Veil", "4", NumberKindVolume, 0,
		},
		{
			"Ultimate Spider-Man Omnibus v02 (2023).cbz",
			"Ultimate Spider-Man Omnibus", "2", NumberKindVolume, 2023,
		},
		{
			"Spider-Man #001.5.cbz",
			"Spider-Man", "1.5", NumberKindIssue, 0,
		},
		{
			"Batman #012A.cbz",
			"Batman", "12A", NumberKindIssue, 0,
		},
		{
			"Spider-Man #-1.cbz",
			"Spider-Man", "-1", NumberKindIssue, 0,
		},
		{
			"Berserk Chapter 025.cbz",
			"Berserk", "25", NumberKindChapter, 0,
		},
		{
			"Transformers Redemption (2015).cbr",
			"", "", NumberKindUnknown, 2015,
		},
		{
			"Unknown Series (Special Edition).cbz",
			"", "", NumberKindUnknown, 0,
		},
		{
			"2001 A Space Odyssey.cbz",
			"", "", NumberKindUnknown, 0,
		},
	}

	for _, test := range tests {
		t.Run(test.filename, func(t *testing.T) {
			result := ParseFilename(test.filename)

			if result.Series != test.series {
				t.Errorf(
					"expected series %q, got %q",
					test.series, result.Series,
				)
			}

			if result.Number != test.number {
				t.Errorf(
					"expected number %q, got %q",
					test.number, result.Number,
				)
			}

			if result.Kind != test.kind {
				t.Errorf(
					"expected kind %q, got %q",
					test.kind, result.Kind,
				)
			}

			year := 0
			if result.Year != nil {
				year = *result.Year
			}

			if year != test.year {
				t.Errorf(
					"expected year %d, got %d",
					test.year, year,
				)
			}
		})
	}
}

// TestParseFilenameSubtitle verifies descriptive subtitles
// are retained independently of the detected series name.
func TestParseFilenameSubtitle(t *testing.T) {
	result := ParseFilename(
		"Veil - Vol.004 - We Need More Yankiis.cbz",
	)

	if result.Title != "We Need More Yankiis" {
		t.Fatalf("incorrect subtitle: %q", result.Title)
	}
}

// TestParseFilenamePreservesSeriesIdentity verifies that
// similarly named series are not normalized into one identity.
func TestParseFilenamePreservesSeriesIdentity(t *testing.T) {
	first := ParseFilename("Feng Shen Ji - c001.cbz")
	second := ParseFilename("Feng Shen Ji II - c001.cbz")
	third := ParseFilename("Feng Shen Ji III - c001.cbz")

	if first.Series == second.Series ||
		first.Series == third.Series ||
		second.Series == third.Series {
		t.Fatal("distinct series names were merged")
	}
}
