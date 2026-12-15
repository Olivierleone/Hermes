package omnibus

import "testing"

func TestNumberedCollectionEligibility(t *testing.T) {
	year := 2000

	refs := []IssueReference{
		{ID: "a", Series: "Example", Number: "8", StartYear: &year},
		{ID: "b", Series: "Example", Number: "9", StartYear: &year},
		{ID: "c", Series: "Example", Number: "10", StartYear: &year},
	}

	if !NumberedCollectionEligible(refs) {
		t.Fatal("Valid single-run collection rejected")
	}

	cases := []struct {
		name   string
		change func([]IssueReference)
	}{
		{"mixed series", func(r []IssueReference) {
			r[1].Series = "Other series"
		}},
		{"different run", func(r []IssueReference) {
			other := 2020
			r[1].StartYear = &other
		}},
		{"duplicate issue", func(r []IssueReference) {
			r[1].Number = "8"
		}},
		{"unknown run", func(r []IssueReference) {
			r[1].StartYear = nil
		}},
		{"variant", func(r []IssueReference) {
			r[1].VariantOfID = "a"
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			copyRefs := append([]IssueReference(nil), refs...)
			tc.change(copyRefs)

			if NumberedCollectionEligible(copyRefs) {
				t.Fatal("Unsafe collection accepted")
			}
		})
	}
}

func TestPrepareNumberedRecovery(t *testing.T) {
	year := 2000

	refs := []IssueReference{
		{ID: "a", Series: "Example", Number: "8", StartYear: &year},
		{ID: "b", Series: "Example", Number: "9", StartYear: &year},
		{ID: "c", Series: "Example", Number: "10", StartYear: &year},
	}

	candidates := []Candidate{
		{Page: 177},
		{Page: 219},
	}

	state := NewNumberedRecognitionState()
	state.Status = "recognizing"
	state.Next = 2

	state.Observations = []NumberedObservation{
		{Page: 177, Number: "8", Confidence: .99, Status: "review_required"},
		{Page: 219, Number: "10", Confidence: .99, Status: "review_required"},
	}

	if err := PrepareNumberedRecovery(
		state, candidates, refs,
	); err != nil {
		t.Fatal(err)
	}

	if state.Status != "recovering" ||
		len(state.Gaps) != 1 ||
		state.Gaps[0].Issue != 9 ||
		state.Gaps[0].PredictedPage != 198 {
		t.Fatal("Incorrect recovery transition", state)
	}

	t.Log("Candidate recognition transitioned to recovery.")
	t.Logf("Missing issue: #%d", state.Gaps[0].Issue)
	t.Logf("Predicted page: %d", state.Gaps[0].PredictedPage)
}
