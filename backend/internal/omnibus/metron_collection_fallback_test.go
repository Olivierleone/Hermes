package omnibus

import (
	"fmt"
	"strings"
	"testing"
)

func TestCollectionArtworkFallback39(t *testing.T) {
	year := 2000

	contents := make([]IssueReference, 39)
	refs := make([]MetronSeriesReference, 39)

	for i := range contents {
		number := fmt.Sprint(i + 1)

		contents[i] = IssueReference{
			GCDID:     fmt.Sprint(10000 + i),
			Series:    "Ultimate Spider-Man",
			Number:    number,
			StartYear: &year,
		}

		refs[i] = MetronSeriesReference{
			MetronID:  73959 + i,
			SeriesID:  5537,
			Series:    "Ultimate Spider-Man",
			Number:    number,
			StartYear: 2000,
			RunVolume: 1,
			CoverHash: fmt.Sprintf("%016x", i+1),
			Source:    "metron",
		}
	}

	if err := validateGCDCollectionArtwork(contents, refs); err != nil {
		t.Fatalf("complete fallback collection rejected: %v", err)
	}

	cases := []struct {
		name   string
		change func([]MetronSeriesReference)
	}{
		{"duplicate Metron ID", func(r []MetronSeriesReference) {
			r[1].MetronID = r[0].MetronID
		}},
		{"duplicate issue number", func(r []MetronSeriesReference) {
			r[1].Number = r[0].Number
		}},
		{"conflicting GCD", func(r []MetronSeriesReference) {
			r[0].GCDID = "999999"
		}},
		{"different series ID", func(r []MetronSeriesReference) {
			r[0].SeriesID = 9999
		}},
		{"different year", func(r []MetronSeriesReference) {
			r[0].StartYear = 2009
		}},
		{"unverified canonical identity", func(r []MetronSeriesReference) {
			r[0].CanonicalID = "unverified"
		}},
		{"missing artwork", func(r []MetronSeriesReference) {
			r[0].CoverHash = ""
		}},
		{"invalid artwork", func(r []MetronSeriesReference) {
			r[0].CoverHash = strings.Repeat("z", 16)
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			modified := append([]MetronSeriesReference(nil), refs...)
			tc.change(modified)

			if err := validateGCDCollectionArtwork(contents, modified); err == nil {
				t.Fatal("unsafe collection accepted")
			}
		})
	}

	if err := validateGCDCollectionArtwork(contents, refs[:38]); err == nil {
		t.Fatal("incomplete collection accepted")
	}

	for _, ref := range refs {
		if ref.GCDID != "" || ref.CanonicalID != "" {
			t.Fatal("external identity was fabricated")
		}
	}
}
