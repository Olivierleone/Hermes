package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"

	"hermes/internal/omnibus"
)

type automaticAcceptanceReport struct {
	IssueSummary *omnibus.IssueAcceptanceSummary `json:"issueSummary,omitempty"`
	Version      string                          `json:"version"`
	Mode         string                          `json:"mode"`
	Status       string                          `json:"status"`
	Candidates   int                             `json:"candidates"`
	Secondary    int                             `json:"secondary"`
	Review       int                             `json:"review"`
	Decisions    []omnibus.AcceptanceDecision    `json:"decisions,omitempty"`
}

// Shadow acceptance never writes verified issue mappings.
func automaticAcceptanceEnabled() bool {
	return os.Getenv("HERMES_OMNIBUS_ACCEPTANCE_SHADOW") == "1"
}

// Read only real canonical identities associated with the
// selected collection. Never use temporary position IDs.
func loadAcceptanceCanonicalReferences(
	ctx context.Context,
	db *sql.DB,
	bookID string,
) (map[string]omnibus.IssueReference, error) {
	rows, err := db.QueryContext(ctx, `
SELECT DISTINCT ii.id,ii.reference_json,ci.position
FROM collected_edition_issues ci
JOIN issue_identities ii
    ON ii.reference_json = ci.reference_json
WHERE ci.book_id = ?
ORDER BY ii.id
LIMIT 2001
`, bookID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	refs := make(map[string]omnibus.IssueReference)
	count := 0

	for rows.Next() {
		count++

		if count > 2000 {
			return nil, omnibus.ErrLimit
		}

		var id, encoded string
		var position int

		if err := rows.Scan(&id, &encoded, &position); err != nil {
			return nil, err
		}

		var reference omnibus.IssueReference

		if err := json.Unmarshal(
			[]byte(encoded), &reference,
		); err != nil {
			return nil, err
		}

		if id == "" {
			continue
		}

		reference.ID = id
		reference.Position = position

		// Repeated appearances cannot be safely collapsed
		// into a unique automatic location.
		if previous, exists := refs[id]; exists &&
			previous.Position != position {
			return nil, omnibus.ErrLimit
		}
		refs[id] = reference
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return refs, nil
}

func summarizeAcceptance(
	decisions []omnibus.AcceptanceDecision,
) automaticAcceptanceReport {
	report := automaticAcceptanceReport{
		Version:   omnibus.AutomaticAcceptanceVersion,
		Mode:      "shadow",
		Status:    "evaluated",
		Decisions: decisions,
	}

	for _, decision := range decisions {
		switch decision.Status {
		case omnibus.AcceptanceCandidate:
			report.Candidates++
		case omnibus.AcceptanceSecondary:
			report.Secondary++
		default:
			report.Review++
		}
	}

	return report
}

func (a *API) analysisAcceptanceReport(
	ctx context.Context,
	bookID string,
	pageCount int,
	jobStatus string,
	checkpoint analysisCheckpoint,
) automaticAcceptanceReport {
	report := automaticAcceptanceReport{
		Version: omnibus.AutomaticAcceptanceVersion,
		Mode:    "shadow",
		Status:  "disabled",
	}

	if !automaticAcceptanceEnabled() {
		return report
	}

	if jobStatus != "complete" {
		report.Status = "analysis_incomplete"
		return report
	}

	if checkpoint.Catalog == nil ||
		(checkpoint.Catalog.Status != "matched" &&
			checkpoint.Catalog.Status != "family_confirmed") {
		report.Status = "catalog_unavailable"
		return report
	}

	if checkpoint.Artwork == nil ||
		checkpoint.Artwork.Status != "complete" {
		report.Status = "artwork_incomplete"
		return report
	}

	if checkpoint.Selection == nil ||
		checkpoint.Selection.Truncated {
		report.Status = "candidate_coverage_incomplete"
		return report
	}

	if len(checkpoint.ArtworkFusion) == 0 ||
		len(checkpoint.ArtworkReferences) == 0 {
		report.Status = "evidence_unavailable"
		return report
	}

	refs, err := loadAcceptanceCanonicalReferences(
		ctx, a.db, bookID,
	)

	if err != nil || len(refs) == 0 {
		report.Status = "canonical_references_unavailable"
		return report
	}

	canonical, err :=
		omnibus.ResolveAcceptanceCanonicalIDs(
			checkpoint.ArtworkReferences,
			refs,
		)

	if err != nil {
		report.Status = "canonical_resolution_failed"
		return report
	}

	decisions, err :=
		omnibus.EvaluateAutomaticAcceptance(
			checkpoint.ArtworkFusion,
			canonical,
			pageCount,
		)

	if err != nil {
		report.Status = "evaluation_failed"
		return report
	}

	decisions = resolveAcceptanceObservationIDs(
		decisions,
		checkpoint.ArtworkFusion,
		refs,
	)

	report = summarizeAcceptance(decisions)

	issueEvidence := mergeAcceptanceRecovery(
		decisions,
		checkpoint.CollectionArtworkResults,
		canonical,
		pageCount,
	)

	summary, err := omnibus.BuildIssueAcceptance(
		refs, issueEvidence,
	)

	if err != nil {
		report.Status = "issue_consolidation_failed"
		return report
	}

	report.IssueSummary = &summary

	return report
}

// Resolve known OCR identities for issue-level diagnostics.
// This never upgrades the confidence or acceptance status
// of any recognition observation.
func resolveAcceptanceObservationIDs(
	decisions []omnibus.AcceptanceDecision,
	fusion []omnibus.ArtworkFusionResult,
	expected map[string]omnibus.IssueReference,
) []omnibus.AcceptanceDecision {
	byPage := make(
		map[int][]omnibus.ArtworkFusionResult,
	)

	for _, row := range fusion {
		byPage[row.Page] = append(
			byPage[row.Page], row,
		)
	}

	result := append(
		[]omnibus.AcceptanceDecision(nil),
		decisions...,
	)

	for i := range result {
		decision := &result[i]

		// Existing resolved identities are preserved.
		if decision.IssueID != "" ||
			decision.Status == omnibus.AcceptanceCandidate {
			continue
		}

		rows := byPage[decision.Page]

		if len(rows) != 1 {
			continue
		}

		row := rows[0]

		if row.Status != "ocr_only" ||
			len(row.OCRIssueIDs) != 1 {
			continue
		}

		id := row.OCRIssueIDs[0]
		ref, exists := expected[id]

		if !exists ||
			id == "" ||
			ref.VariantOfID != "" ||
			ref.CollectionRole == "cover_only" {
			continue
		}

		decision.IssueID = id
	}

	return result
}
