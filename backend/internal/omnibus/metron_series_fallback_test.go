package omnibus

import "testing"

func TestCollectionSeriesFallback(t *testing.T) {
	year := 2000

	issue := IssueReference{
		GCDID:     "12345",
		Series:    "Ultimate Spider-Man",
		Number:    "28",
		StartYear: &year,
	}

	ref := MetronSeriesReference{
		MetronID:  73988,
		SeriesID:  5537,
		Series:    "Ultimate Spider-Man",
		Number:    "28",
		StartYear: 2000,
		RunVolume: 1,
		Source:    "metron",
	}

	if !collectionSeriesFallbackMatches(issue, ref) {
		t.Fatal("expected collection-scoped match")
	}

	cases := []struct {
		name   string
		change func(*MetronSeriesReference)
	}{
		{"conflicting GCD", func(r *MetronSeriesReference) {
			r.GCDID = "99999"
		}},
		{"wrong year", func(r *MetronSeriesReference) {
			r.StartYear = 2009
		}},
		{"wrong series", func(r *MetronSeriesReference) {
			r.Series = "Amazing Spider-Man"
		}},
		{"wrong number", func(r *MetronSeriesReference) {
			r.Number = "29"
		}},
		{"unknown volume", func(r *MetronSeriesReference) {
			r.RunVolume = 0
		}},
		{"invalid series ID", func(r *MetronSeriesReference) {
			r.SeriesID = 0
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := ref
			tc.change(&candidate)

			if collectionSeriesFallbackMatches(issue, candidate) {
				t.Fatal("unsafe fallback accepted")
			}
		})
	}

	volume := 2
	issue.RunVolume = &volume

	if collectionSeriesFallbackMatches(issue, ref) {
		t.Fatal("conflicting known volume accepted")
	}
}
