package api

import (
	"testing"

	"hermes/internal/omnibus"
)

func TestAcceptanceRecoveryRemainsSecondary(t *testing.T) {
	rows := mergeAcceptanceRecovery(
		nil,
		[]omnibus.CollectionArtworkResult{
			{
				MetronID: 100,
				Page:     72,
				Status:   "review_required",
			},
		},
		map[int]string{100: "issue-a"},
		900,
	)

	if len(rows) != 1 ||
		rows[0].Status != omnibus.AcceptanceSecondary ||
		rows[0].IssueID != "issue-a" ||
		rows[0].Page != 72 {
		t.Fatal("invalid recovery decision", rows)
	}
}

func TestAcceptanceRecoveryCompetingIdentity(t *testing.T) {
	original := []omnibus.AcceptanceDecision{
		{
			IssueID: "issue-a",
			Page:    72,
			Status:  omnibus.AcceptanceCandidate,
		},
	}

	rows := mergeAcceptanceRecovery(
		original,
		[]omnibus.CollectionArtworkResult{
			{
				MetronID: 200,
				Page:     72,
				Status:   "review_required",
			},
		},
		map[int]string{200: "issue-b"},
		900,
	)

	if len(rows) != 2 {
		t.Fatal("missing conflicting evidence", rows)
	}

	for _, row := range rows {
		if row.Status != omnibus.AcceptanceReview {
			t.Fatal("competing identity accepted", row)
		}
	}

	if original[0].Status != omnibus.AcceptanceCandidate {
		t.Fatal("original evidence modified")
	}
}

func TestAcceptanceRecoveryConflict(t *testing.T) {
	rows := mergeAcceptanceRecovery(
		nil,
		[]omnibus.CollectionArtworkResult{
			{
				MetronID: 100,
				Status:   "conflict",
			},
		},
		map[int]string{100: "issue-a"},
		900,
	)

	if len(rows) != 1 ||
		rows[0].Status != omnibus.AcceptanceReview ||
		rows[0].Page != 0 {
		t.Fatal("recovery conflict lost", rows)
	}
}

func TestAcceptanceRecoveryDuplicate(t *testing.T) {
	rows := mergeAcceptanceRecovery(
		[]omnibus.AcceptanceDecision{
			{
				IssueID: "issue-a",
				Page:    72,
				Status:  omnibus.AcceptanceSecondary,
			},
		},
		[]omnibus.CollectionArtworkResult{
			{
				MetronID: 100,
				Page:     72,
				Status:   "review_required",
			},
		},
		map[int]string{100: "issue-a"},
		900,
	)

	if len(rows) != 1 {
		t.Fatal("duplicate observation retained", rows)
	}
}

func TestAcceptanceRecoveryInvalidPage(t *testing.T) {
	rows := mergeAcceptanceRecovery(
		nil,
		[]omnibus.CollectionArtworkResult{
			{
				MetronID: 100,
				Page:     901,
				Status:   "review_required",
			},
		},
		map[int]string{100: "issue-a"},
		900,
	)

	if len(rows) != 1 ||
		rows[0].Page != 0 ||
		rows[0].Status != omnibus.AcceptanceReview {
		t.Fatal("invalid recovery page trusted", rows)
	}
}
