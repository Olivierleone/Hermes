package omnibus

import "sort"

const IssueAcceptanceVersion = "issue-acceptance-v1"

type IssueAcceptanceDecision struct {
	IssueID       string               `json:"issueId"`
	Series        string               `json:"series"`
	Number        string               `json:"number"`
	Position      int                  `json:"position"`
	Status        string               `json:"status"`
	Reason        string               `json:"reason"`
	CandidatePage int                  `json:"candidatePage,omitempty"`
	Evidence      []AcceptanceDecision `json:"evidence,omitempty"`
}

type IssueAcceptanceSummary struct {
	Version                string                    `json:"version"`
	Expected               int                       `json:"expected"`
	Candidates             int                       `json:"candidates"`
	Secondary              int                       `json:"secondary"`
	Review                 int                       `json:"review"`
	Unresolved             int                       `json:"unresolved"`
	UnassignedObservations int                       `json:"unassignedObservations"`
	Issues                 []IssueAcceptanceDecision `json:"issues"`
}

// BuildIssueAcceptance groups recognition decisions around
// canonical expected issues. It never infers reading boundaries
// or modifies verified mappings.
func BuildIssueAcceptance(
	expected map[string]IssueReference,
	decisions []AcceptanceDecision,
) (IssueAcceptanceSummary, error) {
	report := IssueAcceptanceSummary{
		Version: IssueAcceptanceVersion,
		Issues:  []IssueAcceptanceDecision{},
	}

	if len(expected) > 2000 ||
		len(decisions) > MaxCandidates {
		return report, ErrLimit
	}

	grouped := make(map[string][]AcceptanceDecision)
	eligible := make(map[string]IssueReference)

	for id, ref := range expected {
		if id == "" ||
			ref.Series == "" ||
			ref.Number == "" ||
			ref.VariantOfID != "" ||
			ref.CollectionRole == "cover_only" {
			continue
		}

		eligible[id] = ref
	}

	for _, decision := range decisions {
		if _, ok := eligible[decision.IssueID]; !ok {
			report.UnassignedObservations++
			continue
		}

		grouped[decision.IssueID] = append(
			grouped[decision.IssueID], decision,
		)
	}

	for id, ref := range eligible {
		evidence := grouped[id]

		row := IssueAcceptanceDecision{
			IssueID:  id,
			Series:   ref.Series,
			Number:   ref.Number,
			Position: ref.Position,
			Status:   "unresolved",
			Reason:   "no_identity_evidence",
			Evidence: evidence,
		}

		accepted := 0
		secondary := 0
		review := 0
		candidatePage := 0

		for _, item := range evidence {
			switch item.Status {
			case AcceptanceCandidate:
				accepted++
				candidatePage = item.Page

			case AcceptanceSecondary:
				secondary++

			default:
				review++
			}
		}

		switch {
		case review > 0:
			row.Status = AcceptanceReview
			row.Reason = "conflicting_or_unresolved_evidence"
			report.Review++

		case accepted > 1:
			row.Status = AcceptanceReview
			row.Reason = "multiple_acceptance_candidates"
			report.Review++

		case accepted == 1 && secondary > 0:
			row.Status = AcceptanceReview
			row.Reason = "additional_identity_observations"
			report.Review++

		case accepted == 1 && candidatePage > 0:
			row.Status = AcceptanceCandidate
			row.Reason = "unique_corroborated_candidate"
			row.CandidatePage = candidatePage
			report.Candidates++

		case accepted == 1:
			row.Status = AcceptanceReview
			row.Reason = "invalid_candidate_page"
			report.Review++

		case secondary > 0:
			row.Status = AcceptanceSecondary
			row.Reason = "additional_corroboration_required"
			report.Secondary++

		default:
			report.Unresolved++
		}

		report.Issues = append(report.Issues, row)
	}

	sort.Slice(report.Issues, func(i, j int) bool {
		a, b := report.Issues[i], report.Issues[j]

		if a.Position != b.Position {
			return a.Position < b.Position
		}

		return a.IssueID < b.IssueID
	})

	report.Expected = len(report.Issues)

	return report, nil
}
