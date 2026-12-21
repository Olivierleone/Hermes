package omnibus

import (
	"fmt"
	"testing"
)

func TestIssueAcceptanceConsolidation(t *testing.T) {
	expected := make(map[string]IssueReference)

	for i := 1; i <= 42; i++ {
		id := fmt.Sprintf("issue-%02d", i)

		expected[id] = IssueReference{
			ID:       id,
			Series:   "Validation Series",
			Number:   fmt.Sprint(i),
			Position: i,
		}
	}

	var decisions []AcceptanceDecision

	for i := 1; i <= 36; i++ {
		status := AcceptanceCandidate

		if i > 21 {
			status = AcceptanceSecondary
		}

		decisions = append(
			decisions,
			AcceptanceDecision{
				IssueID: fmt.Sprintf("issue-%02d", i),
				Page:    i * 20,
				Status:  status,
			},
		)
	}

	for i := 0; i < 162; i++ {
		decisions = append(
			decisions,
			AcceptanceDecision{
				Page:   i + 1,
				Status: AcceptanceReview,
				Reason: "unsupported_evidence",
			},
		)
	}

	report, err := BuildIssueAcceptance(
		expected, decisions,
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.Expected != 42 ||
		report.Candidates != 21 ||
		report.Secondary != 15 ||
		report.Unresolved != 6 ||
		report.Review != 0 ||
		report.UnassignedObservations != 162 {
		t.Fatalf("unexpected summary: %+v", report)
	}

	for i, row := range report.Issues {
		if row.Position != i+1 {
			t.Fatal("collection order not preserved", row)
		}
	}
}

func TestIssueAcceptanceConflicts(t *testing.T) {
	expected := map[string]IssueReference{
		"issue-a": {
			Series: "Validation",
			Number: "1",
		},
	}

	cases := [][]AcceptanceDecision{
		{
			{
				IssueID: "issue-a",
				Page:    20,
				Status:  AcceptanceCandidate,
			},
			{
				IssueID: "issue-a",
				Page:    40,
				Status:  AcceptanceCandidate,
			},
		},
		{
			{
				IssueID: "issue-a",
				Page:    20,
				Status:  AcceptanceCandidate,
			},
			{
				IssueID: "issue-a",
				Page:    40,
				Status:  AcceptanceReview,
			},
		},
		{
			{
				IssueID: "issue-a",
				Page:    20,
				Status:  AcceptanceCandidate,
			},
			{
				IssueID: "issue-a",
				Page:    40,
				Status:  AcceptanceSecondary,
			},
		},
	}

	for _, decisions := range cases {
		report, err := BuildIssueAcceptance(
			expected, decisions,
		)

		if err != nil ||
			report.Candidates != 0 ||
			report.Review != 1 ||
			report.Issues[0].CandidatePage != 0 {
			t.Fatal("ambiguous evidence accepted",
				report, err)
		}
	}
}

func TestIssueAcceptanceUnknownIdentity(t *testing.T) {
	expected := map[string]IssueReference{
		"issue-a": {
			Series: "Validation",
			Number: "1",
		},
	}

	report, err := BuildIssueAcceptance(
		expected,
		[]AcceptanceDecision{
			{
				IssueID: "unknown",
				Page:    20,
				Status:  AcceptanceCandidate,
			},
		},
	)

	if err != nil ||
		report.Unresolved != 1 ||
		report.Candidates != 0 ||
		report.UnassignedObservations != 1 {
		t.Fatal("unknown identity accepted", report, err)
	}
}

func TestIssueAcceptanceExcludedReferences(t *testing.T) {
	expected := map[string]IssueReference{
		"cover": {
			Series:         "Validation",
			Number:         "1",
			CollectionRole: "cover_only",
		},
		"variant": {
			Series:      "Validation",
			Number:      "2",
			VariantOfID: "original",
		},
		"original": {
			Series: "Validation",
			Number: "2",
		},
	}

	report, err := BuildIssueAcceptance(expected, nil)

	if err != nil ||
		report.Expected != 1 ||
		report.Unresolved != 1 {
		t.Fatal("ineligible references included",
			report, err)
	}
}

func TestIssueAcceptanceInvalidPage(t *testing.T) {
	expected := map[string]IssueReference{
		"issue-a": {
			Series: "Validation",
			Number: "1",
		},
	}

	report, err := BuildIssueAcceptance(
		expected,
		[]AcceptanceDecision{
			{
				IssueID: "issue-a",
				Status:  AcceptanceCandidate,
				Page:    0,
			},
		},
	)

	if err != nil ||
		report.Review != 1 ||
		report.Candidates != 0 {
		t.Fatal("invalid page accepted", report, err)
	}
}
