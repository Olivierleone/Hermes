package omnibus

import "testing"

func TestCollectionGapAcrossSeries(t *testing.T) {
	refs := []IssueReference{
		{ID: "a12", Series: "Series A", Number: "12", Position: 1},
		{ID: "b1", Series: "Series B", Number: "1", Position: 2},
		{ID: "b2", Series: "Series B", Number: "2", Position: 3},
	}

	anchors := []CollectionAnchor{
		{IssueID: "a12", Page: 100, Confidence: .99},
		{IssueID: "b2", Page: 144, Confidence: .99},
	}

	gaps := PlanCollectionGaps(anchors, refs)

	if len(gaps) != 1 {
		t.Fatalf("expected one gap, got %+v", gaps)
	}

	gap := gaps[0]

	if gap.Reference.ID != "b1" ||
		gap.PredictedPage != 122 {
		t.Fatalf("incorrect collection gap: %+v", gap)
	}

	pages := CollectionGapSearchOrder(
		gap, NumberedRecoverySearchLimit,
	)

	if len(pages) != 8 || pages[0] != 122 {
		t.Fatalf("incorrect search order: %v", pages)
	}
}

func TestCollectionGapMultipleMissingIssues(t *testing.T) {
	refs := []IssueReference{
		{ID: "a", Position: 1},
		{ID: "b", Position: 2},
		{ID: "c", Position: 3},
		{ID: "d", Position: 4},
		{ID: "e", Position: 5},
	}

	anchors := []CollectionAnchor{
		{IssueID: "a", Page: 100, Confidence: .99},
		{IssueID: "e", Page: 192, Confidence: .99},
	}

	gaps := PlanCollectionGaps(anchors, refs)

	if len(gaps) != 3 {
		t.Fatalf("expected three gaps, got %+v", gaps)
	}

	for i, expected := range []int{123, 146, 169} {
		if gaps[i].PredictedPage != expected {
			t.Fatalf("incorrect prediction: %+v", gaps[i])
		}
	}
}

func TestCollectionGapRejectsConflictingAnchors(t *testing.T) {
	refs := []IssueReference{
		{ID: "a", Position: 1},
		{ID: "b", Position: 2},
		{ID: "c", Position: 3},
	}

	anchors := []CollectionAnchor{
		{IssueID: "a", Page: 100, Confidence: .99},
		{IssueID: "a", Page: 110, Confidence: .99},
		{IssueID: "c", Page: 144, Confidence: .99},
	}

	if gaps := PlanCollectionGaps(anchors, refs); len(gaps) != 0 {
		t.Fatalf("conflicting anchors accepted: %+v", gaps)
	}
}

func TestCollectionGapRejectsDuplicatePositions(t *testing.T) {
	refs := []IssueReference{
		{ID: "a", Position: 1},
		{ID: "b", Position: 1},
		{ID: "c", Position: 3},
	}

	anchors := []CollectionAnchor{
		{IssueID: "a", Page: 100, Confidence: .99},
		{IssueID: "c", Page: 144, Confidence: .99},
	}

	if gaps := PlanCollectionGaps(anchors, refs); len(gaps) != 0 {
		t.Fatalf("duplicate positions accepted: %+v", gaps)
	}
}
