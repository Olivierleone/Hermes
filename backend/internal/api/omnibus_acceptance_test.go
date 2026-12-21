package api

import (
	"context"
	"testing"

	"hermes/internal/omnibus"
)

func TestShadowAcceptanceSummary(t *testing.T) {
	report := summarizeAcceptance(
		[]omnibus.AcceptanceDecision{
			{
				Page:   20,
				Status: omnibus.AcceptanceCandidate,
			},
			{
				Page:   40,
				Status: omnibus.AcceptanceSecondary,
			},
			{
				Page:   60,
				Status: omnibus.AcceptanceReview,
			},
			{
				Page:   80,
				Status: omnibus.AcceptanceCandidate,
			},
		},
	)

	if report.Mode != "shadow" ||
		report.Status != "evaluated" ||
		report.Candidates != 2 ||
		report.Secondary != 1 ||
		report.Review != 1 ||
		len(report.Decisions) != 4 {
		t.Fatal("invalid acceptance summary", report)
	}
}

func TestShadowAcceptanceDisabled(t *testing.T) {
	t.Setenv("HERMES_OMNIBUS_ACCEPTANCE_SHADOW", "0")

	a := &API{}

	result := a.analysisAcceptanceReport(
		context.Background(),
		"test-book",
		900,
		"complete",
		analysisCheckpoint{},
	)

	if result.Status != "disabled" ||
		len(result.Decisions) != 0 {
		t.Fatal("disabled acceptance ran", result)
	}
}

func TestShadowAcceptanceIncomplete(t *testing.T) {
	t.Setenv("HERMES_OMNIBUS_ACCEPTANCE_SHADOW", "1")

	a := &API{}

	result := a.analysisAcceptanceReport(
		context.Background(),
		"test-book",
		900,
		"pending",
		analysisCheckpoint{},
	)

	if result.Status != "analysis_incomplete" ||
		len(result.Decisions) != 0 {
		t.Fatal("incomplete analysis evaluated", result)
	}
}

func TestShadowAcceptanceMissingCatalog(t *testing.T) {
	t.Setenv("HERMES_OMNIBUS_ACCEPTANCE_SHADOW", "1")

	a := &API{}

	result := a.analysisAcceptanceReport(
		context.Background(),
		"test-book",
		900,
		"complete",
		analysisCheckpoint{},
	)

	if result.Status != "catalog_unavailable" ||
		len(result.Decisions) != 0 {
		t.Fatal("missing catalog accepted", result)
	}
}
