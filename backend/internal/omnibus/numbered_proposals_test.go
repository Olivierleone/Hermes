package omnibus

import "testing"

func TestNumberedIssueProposals(t *testing.T) {
	year := 2000

	refs := []IssueReference{
		{ID: "issue-8", Series: "Example", Number: "8", StartYear: &year},
		{ID: "issue-9", Series: "Example", Number: "9", StartYear: &year},
		{ID: "issue-10", Series: "Example", Number: "10", StartYear: &year},
	}

	state := NewNumberedRecognitionState()
	state.Status = "complete"
	state.Next = 2

	state.Observations = []NumberedObservation{
		{Page: 177, Number: "8", Confidence: .99, Status: "review_required"},
		{Page: 219, Number: "10", Confidence: .99, Status: "review_required"},
	}

	state.Gaps = []NumberedGap{
		{Issue: 9, FirstPage: 178, LastPage: 218, PredictedPage: 198},
	}

	state.Recoveries = []NumberedRecovery{
		{
			Issue:      9,
			Page:       198,
			Confidence: .998,
			Checked:    1,
			Status:     "review_required",
		},
	}

	state.NextGap = 1

	proposals := NumberedIssueProposals(state, refs)

	if len(proposals) != 3 {
		t.Fatal("Expected three proposals", proposals)
	}

	expected := []string{
		"issue-8",
		"issue-9",
		"issue-10",
	}

	for i, proposal := range proposals {
		if proposal.IssueID != expected[i] ||
			!proposal.ReviewRequired ||
			proposal.Status != "review_required" ||
			proposal.State == ProposalStateVerified ||
			proposal.CoverConfidence != 0 {
			t.Fatal("Unsafe identity proposal", proposal)
		}

		t.Logf(
			"%s | Page %d | %s",
			proposal.IssueID,
			proposal.Page,
			proposal.Status,
		)
	}
}

func TestNumberedIssueProposalConflicts(t *testing.T) {
	year := 2000

	refs := []IssueReference{
		{ID: "a", Series: "Example", Number: "8", StartYear: &year},
		{ID: "b", Series: "Example", Number: "9", StartYear: &year},
		{ID: "c", Series: "Example", Number: "10", StartYear: &year},
	}

	state := NewNumberedRecognitionState()
	state.Status = "complete"
	state.Next = 2

	state.Observations = []NumberedObservation{
		{Page: 177, Number: "8", Confidence: .99, Status: "review_required"},
		{Page: 191, Number: "8", Confidence: .99, Status: "review_required"},
	}

	proposals := NumberedIssueProposals(state, refs)

	if len(proposals) != 2 {
		t.Fatal("Expected competing proposals")
	}

	for _, proposal := range proposals {
		if !proposal.Ambiguous ||
			!proposal.ReviewRequired ||
			proposal.State != ProposalStateAmbiguous {
			t.Fatal("Conflict incorrectly accepted")
		}
	}

	t.Log("Duplicate identity locations marked ambiguous.")
}
