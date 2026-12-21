package omnibus

import "testing"

func TestGCDBridgeMissingVolume(t *testing.T) {
	year := 2000

	issue := IssueReference{
		GCDID:      "12345",
		Series:     "Ultimate Spider-Man",
		Number:     "1",
		NumberKind: "issue",
		StartYear:  &year,
	}

	ref := MetronSeriesReference{
		GCDID:     "12345",
		Series:    "Ultimate Spider-Man",
		Number:    "1",
		StartYear: 2000,
		RunVolume: 2,
		MetronID:  100,
		SeriesID:  10,
		Source:    "metron",
	}

	if !gcdBridgeMatches(issue, ref) {
		t.Fatal("exact GCD identity should recover missing volume")
	}

	wrongID := ref
	wrongID.GCDID = "99999"

	if gcdBridgeMatches(issue, wrongID) {
		t.Fatal("accepted incorrect GCD identity")
	}

	wrongYear := ref
	wrongYear.StartYear = 2009

	if gcdBridgeMatches(issue, wrongYear) {
		t.Fatal("accepted incorrect starting year")
	}

	wrongNumber := ref
	wrongNumber.Number = "2"

	if gcdBridgeMatches(issue, wrongNumber) {
		t.Fatal("accepted incorrect issue number")
	}

	wrongSeries := ref
	wrongSeries.Series = "Amazing Spider-Man"

	if gcdBridgeMatches(issue, wrongSeries) {
		t.Fatal("accepted incorrect series")
	}

	missingVolume := ref
	missingVolume.RunVolume = 0

	if gcdBridgeMatches(issue, missingVolume) {
		t.Fatal("accepted missing external volume")
	}

	knownVolume := 1
	issue.RunVolume = &knownVolume

	if gcdBridgeMatches(issue, ref) {
		t.Fatal("overrode known internal volume")
	}
}

func TestGCDBridgeAnnualExclusion(t *testing.T) {
	year := 2000

	contents := []IssueReference{
		{
			GCDID:      "100",
			Series:     "Ultimate Spider-Man",
			Number:     "1",
			NumberKind: "issue",
			StartYear:  &year,
		},
		{
			GCDID:      "101",
			Series:     "Ultimate Spider-Man",
			Number:     "2",
			NumberKind: "issue",
			StartYear:  &year,
		},
		{
			GCDID:      "102",
			Series:     "Ultimate Spider-Man Annual",
			Number:     "1",
			NumberKind: "annual",
			StartYear:  &year,
		},
	}

	expected, err := gcdBridgeExpected(contents)

	if err != nil {
		t.Fatal(err)
	}

	if len(expected) != 2 {
		t.Fatalf("expected 2 eligible issues, got %d", len(expected))
	}

	if _, exists := expected["102"]; exists {
		t.Fatal("unsupported annual entered artwork manifest")
	}

	contents[1].GCDID = "100"

	if _, err := gcdBridgeExpected(contents); err == nil {
		t.Fatal("accepted duplicate GCD identity")
	}

	contents[1].GCDID = ""

	if _, err := gcdBridgeExpected(contents); err == nil {
		t.Fatal("accepted missing GCD identity")
	}
}
