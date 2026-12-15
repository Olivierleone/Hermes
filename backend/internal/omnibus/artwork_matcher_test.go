package omnibus

import "testing"

func TestArtworkMatcherExactMatch(t *testing.T) {
	matcher, err := NewArtworkMatcher(
		[]MetronSeriesReference{
			{
				MetronID:  10,
				CoverHash: "0000000000000000",
			},
			{
				MetronID:  20,
				CoverHash: "ffffffffffffffff",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := matcher.MatchHashes(
		4, []string{"0000000000000001"},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Accepted ||
		result.MetronID != 10 ||
		result.Distance != 1 ||
		result.Gap != 62 {
		t.Fatal("Incorrect artwork match", result)
	}

	t.Log("Strong artwork match accepted for review.")
}

func TestArtworkMatcherRejectsAmbiguity(t *testing.T) {
	matcher, err := NewArtworkMatcher(
		[]MetronSeriesReference{
			{
				MetronID:  10,
				CoverHash: "0000000000000000",
			},
			{
				MetronID:  20,
				CoverHash: "0000000000000003",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := matcher.MatchHashes(
		4, []string{"0000000000000001"},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Accepted || result.Gap != 0 {
		t.Fatal("Ambiguous match accepted", result)
	}

	t.Log("Equally plausible identities rejected.")
}

func TestArtworkMatcherAdaptiveMinimum(t *testing.T) {
	matcher, err := NewArtworkMatcher(
		[]MetronSeriesReference{
			{
				MetronID:  10,
				CoverHash: "0000000000000000",
			},
			{
				MetronID:  20,
				CoverHash: "ffffffffffffffff",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := matcher.MatchHashes(
		4, []string{
			"aaaaaaaaaaaaaaaa",
			"0000000000000003",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Accepted ||
		result.MetronID != 10 ||
		result.Distance != 2 {
		t.Fatal("Adaptive minimum incorrect", result)
	}

	t.Log("Best crop selected across artwork hashes.")
}

func TestArtworkMatcherRejectsIncompleteReferences(t *testing.T) {
	_, err := NewArtworkMatcher(
		[]MetronSeriesReference{
			{
				MetronID:  10,
				CoverHash: "0000000000000000",
			},
			{
				MetronID:  20,
				CoverHash: "",
			},
		},
	)

	if err == nil {
		t.Fatal("Incomplete manifest accepted")
	}

	t.Log("Incomplete reference manifest rejected.")
}
