package omnibus

import "testing"

func canonicalAcceptanceFixture() (
	MetronSeriesReference,
	IssueReference,
) {
	year := 2000
	volume := 1

	return MetronSeriesReference{
		MetronID:  100,
		Series:    "Ultimate Spider-Man",
		Number:    "28",
		StartYear: year,
		RunVolume: volume,
	}, IssueReference{
		Series:     "Ultimate Spider-Man",
		Number:     "28",
		StartYear:  &year,
		RunVolume:  &volume,
		NumberKind: "issue",
	}
}

func TestAcceptanceCanonicalExactMatch(t *testing.T) {
	external, internal := canonicalAcceptanceFixture()

	// Imported canonical IDs are not trusted.
	external.CanonicalID = "untrusted-id"

	got, err := ResolveAcceptanceCanonicalIDs(
		[]MetronSeriesReference{external},
		map[string]IssueReference{
			"correct-issue": internal,
		},
	)

	if err != nil ||
		len(got) != 1 ||
		got[100] != "correct-issue" {
		t.Fatal("canonical identity mismatch", got, err)
	}
}

func TestAcceptanceCanonicalRejectsIncomplete(t *testing.T) {
	cases := []struct {
		name   string
		change func(
			*MetronSeriesReference,
			*IssueReference,
		)
	}{
		{
			"wrong series",
			func(e *MetronSeriesReference, i *IssueReference) {
				e.Series = "Amazing Spider-Man"
			},
		},
		{
			"wrong number",
			func(e *MetronSeriesReference, i *IssueReference) {
				e.Number = "29"
			},
		},
		{
			"wrong publication run",
			func(e *MetronSeriesReference, i *IssueReference) {
				e.StartYear = 2024
			},
		},
		{
			"wrong volume",
			func(e *MetronSeriesReference, i *IssueReference) {
				e.RunVolume = 2
			},
		},
		{
			"unknown year",
			func(e *MetronSeriesReference, i *IssueReference) {
				i.StartYear = nil
			},
		},
		{
			"unknown volume",
			func(e *MetronSeriesReference, i *IssueReference) {
				i.RunVolume = nil
			},
		},
		{
			"unknown external year",
			func(e *MetronSeriesReference, i *IssueReference) {
				e.StartYear = 0
			},
		},
		{
			"variant identity",
			func(e *MetronSeriesReference, i *IssueReference) {
				i.VariantOfID = "original"
			},
		},
		{
			"cover-only relationship",
			func(e *MetronSeriesReference, i *IssueReference) {
				i.CollectionRole = "cover_only"
			},
		},
		{
			"different number kind",
			func(e *MetronSeriesReference, i *IssueReference) {
				i.NumberKind = "annual"
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			external, internal :=
				canonicalAcceptanceFixture()

			tc.change(&external, &internal)

			got, err := ResolveAcceptanceCanonicalIDs(
				[]MetronSeriesReference{external},
				map[string]IssueReference{
					"issue-a": internal,
				},
			)

			if err != nil || len(got) != 0 {
				t.Fatal("invalid identity resolved", got, err)
			}
		})
	}
}

func TestAcceptanceCanonicalAmbiguity(t *testing.T) {
	external, internal := canonicalAcceptanceFixture()

	got, err := ResolveAcceptanceCanonicalIDs(
		[]MetronSeriesReference{external},
		map[string]IssueReference{
			"issue-a": internal,
			"issue-b": internal,
		},
	)

	if err != nil || len(got) != 0 {
		t.Fatal("ambiguous internal identity", got, err)
	}

	duplicate := external
	duplicate.MetronID = 200

	got, err = ResolveAcceptanceCanonicalIDs(
		[]MetronSeriesReference{
			external, duplicate,
		},
		map[string]IssueReference{
			"issue-a": internal,
		},
	)

	if err != nil || len(got) != 0 {
		t.Fatal("ambiguous external identity", got, err)
	}

	got, err = ResolveAcceptanceCanonicalIDs(
		[]MetronSeriesReference{
			external, external,
		},
		map[string]IssueReference{
			"issue-a": internal,
		},
	)

	if err != nil || len(got) != 0 {
		t.Fatal("duplicate external ID", got, err)
	}
}

func TestAcceptanceCanonicalPolicyIntegration(t *testing.T) {
	external, internal := canonicalAcceptanceFixture()

	canonical, err := ResolveAcceptanceCanonicalIDs(
		[]MetronSeriesReference{external},
		map[string]IssueReference{
			"issue-a": internal,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	row := acceptanceFixture()

	decisions, err := EvaluateAutomaticAcceptance(
		[]ArtworkFusionResult{row},
		canonical,
		900,
	)

	if err != nil ||
		len(decisions) != 1 ||
		decisions[0].Status != AcceptanceCandidate {
		t.Fatal("canonical policy integration failed",
			decisions, err)
	}
}
