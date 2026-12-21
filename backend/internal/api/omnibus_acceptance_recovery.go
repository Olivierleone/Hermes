package api

import "hermes/internal/omnibus"

// Recovery is supplementary evidence, not independent
// confirmation of identity or reading boundaries.
func mergeAcceptanceRecovery(
	decisions []omnibus.AcceptanceDecision,
	recovery []omnibus.CollectionArtworkResult,
	canonical map[int]string,
	pageCount int,
) []omnibus.AcceptanceDecision {
	result := append(
		[]omnibus.AcceptanceDecision(nil),
		decisions...,
	)

	// Bound recovery observations independently of the
	// original recognition candidate set.
	if len(recovery) > omnibus.MaxMetronSeriesReferences {
		return result
	}

	pageOwners := make(map[int]map[string]bool)

	claim := func(page int, id string) {
		if page < 1 || page > pageCount || id == "" {
			return
		}

		if pageOwners[page] == nil {
			pageOwners[page] = make(map[string]bool)
		}

		pageOwners[page][id] = true
	}

	for _, d := range decisions {
		claim(d.Page, d.IssueID)
	}

	for _, r := range recovery {
		if r.Status == "review_required" {
			claim(r.Page, canonical[r.MetronID])
		}
	}

	// Downgrade candidates if another identity claims
	// the same physical page.
	for i := range result {
		d := &result[i]

		if d.IssueID != "" &&
			len(pageOwners[d.Page]) > 1 {
			d.Status = omnibus.AcceptanceReview
			d.Reason = "competing_page_identity"
		}
	}

	for _, r := range recovery {
		id := canonical[r.MetronID]

		if id == "" {
			continue
		}

		d := omnibus.AcceptanceDecision{
			IssueID:  id,
			MetronID: r.MetronID,
			Status:   omnibus.AcceptanceReview,
			Reason:   "collection_recovery_unresolved",
		}

		switch r.Status {
		case "conflict":
			d.Reason = "collection_recovery_conflict"

		case "review_required":
			if r.Page < 1 || r.Page > pageCount {
				d.Reason = "invalid_recovery_page"
				break
			}

			d.Page = r.Page

			if len(pageOwners[r.Page]) > 1 {
				d.Reason = "competing_page_identity"
				break
			}

			d.Status = omnibus.AcceptanceSecondary
			d.Reason = "collection_recovery_proposal"

		default:
			// An unsuccessful recovery attempt does not
			// create a new candidate location.
			continue
		}

		duplicate := false

		for _, existing := range result {
			if existing.IssueID == d.IssueID &&
				existing.Page == d.Page &&
				existing.Page > 0 &&
				d.Status == omnibus.AcceptanceSecondary &&
				(existing.Status == omnibus.AcceptanceCandidate ||
					existing.Status == omnibus.AcceptanceSecondary) {

				duplicate = true
				break
			}
		}

		if !duplicate {
			result = append(result, d)
		}
	}

	return result
}
