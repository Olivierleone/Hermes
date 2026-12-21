package omnibus

import (
	"fmt"
	"sort"
)

const AutomaticAcceptanceVersion = "automatic-acceptance-v1"

const (
	AcceptanceCandidate = "acceptance_candidate"
	AcceptanceSecondary = "secondary_analysis"
	AcceptanceReview    = "manual_review"
)

// AcceptanceDecision is a shadow-mode recommendation.
// It never represents a verified mapping or story boundary.
type AcceptanceDecision struct {
	Page     int    `json:"page"`
	MetronID int    `json:"metronId,omitempty"`
	IssueID  string `json:"issueId,omitempty"`
	Status   string `json:"status"`
	Reason   string `json:"reason"`
}

// EvaluateAutomaticAcceptance evaluates existing artwork/OCR
// fusion results without modifying database mappings.
//
// External identity agreement must be independently resolved
// to the same canonical internal issue.
//
// Duplicate locations and conflicting evidence remain reviewable.
func EvaluateAutomaticAcceptance(
	rows []ArtworkFusionResult,
	canonical map[int]string,
	pageCount int,
) ([]AcceptanceDecision, error) {
	if pageCount < 1 || pageCount > MaxPages ||
		len(rows) > MaxCandidates ||
		len(canonical) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	pageCounts := make(map[int]int)
	issueCounts := make(map[string]int)
	externalCounts := make(map[int]int)

	for _, row := range rows {
		if row.Page < 1 || row.Page > pageCount {
			return nil, fmt.Errorf(
				"candidate outside archive: %d", row.Page,
			)
		}

		pageCounts[row.Page]++

		if row.MetronID > 0 {
			externalCounts[row.MetronID]++
		}

		identities := make(map[string]bool)

		if id := canonical[row.MetronID]; id != "" {
			identities[id] = true
		}

		for _, id := range row.OCRIssueIDs {
			if id != "" {
				identities[id] = true
			}
		}

		for id := range identities {
			issueCounts[id]++
		}
	}

	decisions := make(
		[]AcceptanceDecision, 0, len(rows),
	)

	for _, row := range rows {
		decision := AcceptanceDecision{
			Page:     row.Page,
			MetronID: row.MetronID,
			Status:   AcceptanceReview,
			Reason:   "insufficient_evidence",
		}

		issueID := canonical[row.MetronID]
		decision.IssueID = issueID

		switch {
		case pageCounts[row.Page] > 1:
			decision.Reason = "duplicate_page"

		case row.Status == "conflict":
			decision.Reason = "conflicting_evidence"

		case len(row.OCRIssueIDs) > 1:
			decision.Reason = "ambiguous_ocr_identity"

		case row.MetronID > 0 &&
			externalCounts[row.MetronID] > 1:
			decision.Reason = "duplicate_external_identity"

		case issueID != "" &&
			issueCounts[issueID] > 1:
			decision.Reason = "duplicate_canonical_identity"

		case row.Status == "artwork_only" ||
			row.Status == "ocr_only":
			decision.Status = AcceptanceSecondary
			decision.Reason = "independent_evidence_required"

		case row.Status != "agreement":
			decision.Reason = "unsupported_evidence"

		case row.MetronID <= 0 || issueID == "":
			decision.Reason = "canonical_identity_unresolved"

		case len(row.OCRIssueIDs) != 1 ||
			row.OCRIssueIDs[0] != issueID:
			decision.Reason = "canonical_identity_mismatch"

		case row.Distance == nil || row.Gap == nil:
			decision.Reason = "missing_artwork_diagnostics"

		case *row.Distance < 0 ||
			*row.Distance > ArtworkMaxDistance ||
			*row.Gap < ArtworkMinGap ||
			*row.Gap > 64-*row.Distance:
			decision.Reason = "invalid_artwork_evidence"

		default:
			decision.Status = AcceptanceCandidate
			decision.Reason = "corroborated_canonical_identity"
		}

		decisions = append(decisions, decision)
	}

	sort.SliceStable(decisions, func(i, j int) bool {
		return decisions[i].Page < decisions[j].Page
	})

	return decisions, nil
}
