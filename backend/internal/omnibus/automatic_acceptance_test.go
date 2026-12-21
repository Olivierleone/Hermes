package omnibus

import "testing"

func acceptanceFixture() ArtworkFusionResult {
	distance := 0
	gap := ArtworkMinGap

	return ArtworkFusionResult{
		Page:           20,
		Status:         "agreement",
		MetronID:       100,
		OCRIssueIDs:    []string{"issue-a"},
		Distance:       &distance,
		Gap:            &gap,
		ReviewRequired: true,
	}
}

func TestAutomaticAcceptancePolicy(t *testing.T) {
	cases := []struct {
		name      string
		change    func(*ArtworkFusionResult)
		canonical map[int]string
		expected  string
		reason    string
	}{
		{
			"corroborated identity",
			func(r *ArtworkFusionResult) {},
			map[int]string{100: "issue-a"},
			AcceptanceCandidate,
			"corroborated_canonical_identity",
		},
		{
			"missing canonical mapping",
			func(r *ArtworkFusionResult) {},
			nil,
			AcceptanceReview,
			"canonical_identity_unresolved",
		},
		{
			"canonical mismatch",
			func(r *ArtworkFusionResult) {},
			map[int]string{100: "issue-b"},
			AcceptanceReview,
			"canonical_identity_mismatch",
		},
		{
			"artwork only",
			func(r *ArtworkFusionResult) {
				r.Status = "artwork_only"
				r.OCRIssueIDs = nil
			},
			map[int]string{100: "issue-a"},
			AcceptanceSecondary,
			"independent_evidence_required",
		},
		{
			"ocr only",
			func(r *ArtworkFusionResult) {
				r.Status = "ocr_only"
				r.MetronID = 0
			},
			nil,
			AcceptanceSecondary,
			"independent_evidence_required",
		},
		{
			"conflicting evidence",
			func(r *ArtworkFusionResult) {
				r.Status = "conflict"
			},
			map[int]string{100: "issue-a"},
			AcceptanceReview,
			"conflicting_evidence",
		},
		{
			"ambiguous OCR",
			func(r *ArtworkFusionResult) {
				r.OCRIssueIDs = []string{
					"issue-a", "issue-b",
				}
			},
			map[int]string{100: "issue-a"},
			AcceptanceReview,
			"ambiguous_ocr_identity",
		},
		{
			"missing artwork diagnostics",
			func(r *ArtworkFusionResult) {
				r.Distance = nil
			},
			map[int]string{100: "issue-a"},
			AcceptanceReview,
			"missing_artwork_diagnostics",
		},
		{
			"weak artwork match",
			func(r *ArtworkFusionResult) {
				distance := ArtworkMaxDistance + 1
				r.Distance = &distance
			},
			map[int]string{100: "issue-a"},
			AcceptanceReview,
			"invalid_artwork_evidence",
		},
		{
			"insufficient artwork margin",
			func(r *ArtworkFusionResult) {
				gap := ArtworkMinGap - 1
				r.Gap = &gap
			},
			map[int]string{100: "issue-a"},
			AcceptanceReview,
			"invalid_artwork_evidence",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := acceptanceFixture()
			tc.change(&row)

			decisions, err := EvaluateAutomaticAcceptance(
				[]ArtworkFusionResult{row},
				tc.canonical,
				900,
			)

			if err != nil {
				t.Fatal(err)
			}

			if len(decisions) != 1 {
				t.Fatal("expected one decision")
			}

			got := decisions[0]

			if got.Status != tc.expected ||
				got.Reason != tc.reason {
				t.Fatalf(
					"got %+v; expected %s / %s",
					got, tc.expected, tc.reason,
				)
			}
		})
	}
}

func TestAutomaticAcceptanceDuplicates(t *testing.T) {
	a := acceptanceFixture()
	b := acceptanceFixture()
	b.Page = 40

	decisions, err := EvaluateAutomaticAcceptance(
		[]ArtworkFusionResult{a, b},
		map[int]string{100: "issue-a"},
		900,
	)

	if err != nil {
		t.Fatal(err)
	}

	for _, row := range decisions {
		if row.Status != AcceptanceReview {
			t.Fatal("duplicate identity accepted", row)
		}
	}

	b.Page = a.Page
	b.MetronID = 200
	b.OCRIssueIDs = []string{"issue-b"}

	decisions, err = EvaluateAutomaticAcceptance(
		[]ArtworkFusionResult{a, b},
		map[int]string{
			100: "issue-a",
			200: "issue-b",
		},
		900,
	)

	if err != nil {
		t.Fatal(err)
	}

	for _, row := range decisions {
		if row.Status != AcceptanceReview ||
			row.Reason != "duplicate_page" {
			t.Fatal("duplicate page accepted", row)
		}
	}
}

func TestAutomaticAcceptanceCanonicalCollision(t *testing.T) {
	a := acceptanceFixture()
	b := acceptanceFixture()

	b.Page = 40
	b.MetronID = 200

	decisions, err := EvaluateAutomaticAcceptance(
		[]ArtworkFusionResult{a, b},
		map[int]string{
			100: "issue-a",
			200: "issue-a",
		},
		900,
	)

	if err != nil {
		t.Fatal(err)
	}

	for _, row := range decisions {
		if row.Status != AcceptanceReview ||
			row.Reason != "duplicate_canonical_identity" {
			t.Fatal("canonical collision accepted", row)
		}
	}
}

func TestAutomaticAcceptanceArchiveBounds(t *testing.T) {
	for _, page := range []int{0, -1, 901} {
		row := acceptanceFixture()
		row.Page = page

		_, err := EvaluateAutomaticAcceptance(
			[]ArtworkFusionResult{row},
			map[int]string{100: "issue-a"},
			900,
		)

		if err == nil {
			t.Fatalf("invalid page accepted: %d", page)
		}
	}
}

func TestAutomaticAcceptanceEmpty(t *testing.T) {
	rows, err := EvaluateAutomaticAcceptance(
		nil, nil, 900,
	)

	if err != nil || len(rows) != 0 {
		t.Fatal("unexpected empty result", rows, err)
	}
}
