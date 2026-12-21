package api

import (
	"testing"

	"hermes/internal/omnibus"
)

func TestIssueAcceptanceResolveOCROnly(t *testing.T) {
	decisions := []omnibus.AcceptanceDecision{
		{
			Page:   20,
			Status: omnibus.AcceptanceSecondary,
			Reason: "independent_evidence_required",
		},
	}

	fusion := []omnibus.ArtworkFusionResult{
		{
			Page:        20,
			Status:      "ocr_only",
			OCRIssueIDs: []string{"issue-a"},
		},
	}

	expected := map[string]omnibus.IssueReference{
		"issue-a": {
			Series:   "Validation Series",
			Number:   "1",
			Position: 1,
		},
	}

	resolved := resolveAcceptanceObservationIDs(
		decisions, fusion, expected,
	)

	if resolved[0].IssueID != "issue-a" ||
		resolved[0].Status != omnibus.AcceptanceSecondary {
		t.Fatal("OCR identity was not safely resolved",
			resolved)
	}

	if decisions[0].IssueID != "" {
		t.Fatal("original evidence was modified")
	}

	report, err := omnibus.BuildIssueAcceptance(
		expected, resolved,
	)

	if err != nil ||
		report.Secondary != 1 ||
		report.Candidates != 0 ||
		report.UnassignedObservations != 0 {
		t.Fatal("unexpected issue summary", report, err)
	}
}

func TestIssueAcceptanceRejectsUnknownOCR(t *testing.T) {
	decisions := []omnibus.AcceptanceDecision{
		{
			Page:   20,
			Status: omnibus.AcceptanceSecondary,
		},
	}

	fusion := []omnibus.ArtworkFusionResult{
		{
			Page:        20,
			Status:      "ocr_only",
			OCRIssueIDs: []string{"temporary-position-id"},
		},
	}

	resolved := resolveAcceptanceObservationIDs(
		decisions, fusion, nil,
	)

	if resolved[0].IssueID != "" {
		t.Fatal("unknown OCR identity trusted", resolved)
	}
}

func TestIssueAcceptanceRejectsAmbiguousOCR(t *testing.T) {
	decisions := []omnibus.AcceptanceDecision{
		{
			Page:   20,
			Status: omnibus.AcceptanceReview,
		},
	}

	fusion := []omnibus.ArtworkFusionResult{
		{
			Page:        20,
			Status:      "ocr_only",
			OCRIssueIDs: []string{"issue-a", "issue-b"},
		},
	}

	expected := map[string]omnibus.IssueReference{
		"issue-a": {
			Series: "Validation",
			Number: "1",
		},
		"issue-b": {
			Series: "Validation",
			Number: "2",
		},
	}

	resolved := resolveAcceptanceObservationIDs(
		decisions, fusion, expected,
	)

	if resolved[0].IssueID != "" ||
		resolved[0].Status != omnibus.AcceptanceReview {
		t.Fatal("ambiguous evidence accepted", resolved)
	}
}

func TestIssueAcceptancePreservesResolvedArtwork(t *testing.T) {
	decisions := []omnibus.AcceptanceDecision{
		{
			Page:    20,
			IssueID: "issue-a",
			Status:  omnibus.AcceptanceCandidate,
		},
	}

	resolved := resolveAcceptanceObservationIDs(
		decisions, nil, nil,
	)

	if resolved[0] != decisions[0] {
		t.Fatal("existing decision modified", resolved)
	}
}

func TestIssueAcceptanceDuplicatePage(t *testing.T) {
	decisions := []omnibus.AcceptanceDecision{
		{
			Page:   20,
			Status: omnibus.AcceptanceReview,
		},
	}

	fusion := []omnibus.ArtworkFusionResult{
		{
			Page:        20,
			Status:      "ocr_only",
			OCRIssueIDs: []string{"issue-a"},
		},
		{
			Page:        20,
			Status:      "ocr_only",
			OCRIssueIDs: []string{"issue-b"},
		},
	}

	expected := map[string]omnibus.IssueReference{
		"issue-a": {Series: "Validation", Number: "1"},
		"issue-b": {Series: "Validation", Number: "2"},
	}

	resolved := resolveAcceptanceObservationIDs(
		decisions, fusion, expected,
	)

	if resolved[0].IssueID != "" {
		t.Fatal("duplicate page identity trusted", resolved)
	}
}
