package omnibus

import "sort"

// MergeNumberedEvidence combines existing visual proposals
// with numbered OCR proposals without accepting identities.
func MergeNumberedEvidence(
	selection Selection,
	numbered []IssueProposal,
) Selection {
	if len(numbered) == 0 {
		return selection
	}

	merged := append(
		[]IssueProposal(nil),
		selection.IssueProposals...,
	)

	for _, incoming := range numbered {
		if incoming.IssueID == "" ||
			incoming.Page < 1 ||
			incoming.Page > MaxPages {
			continue
		}

		incoming.ReviewRequired = true
		incoming.Status = "review_required"

		if incoming.State == ProposalStateVerified {
			incoming.State = ProposalStateProbable
		}

		matched := false

		for i := range merged {
			current := &merged[i]

			if current.Page != incoming.Page ||
				current.IssueID != incoming.IssueID ||
				current.State == ProposalStateRejected ||
				current.State == ProposalStateUnmatched {
				continue
			}

			current.Evidence = append(
				append([]ProposalEvidence(nil), current.Evidence...),
				incoming.Evidence...,
			)

			current.ReviewRequired = true
			current.Status = "review_required"

			if current.Ambiguous || incoming.Ambiguous {
				markNumberedMergeConflict(current)
			} else {
				current.Evidence = append(
					current.Evidence,
					ProposalEvidence{
						Kind:   "numbered_identity_agreement",
						Detail: "Existing and numbered evidence agree",
						Weight: 0,
					},
				)
			}

			matched = true
			break
		}

		if !matched {
			merged = append(merged, incoming)
		}
	}

	byPage := make(map[int]map[string]bool)
	byIdentity := make(map[string]map[int]bool)

	for _, proposal := range merged {
		if proposal.IssueID == "" ||
			proposal.State == ProposalStateRejected ||
			proposal.State == ProposalStateUnmatched {
			continue
		}

		if byPage[proposal.Page] == nil {
			byPage[proposal.Page] = make(map[string]bool)
		}

		if byIdentity[proposal.IssueID] == nil {
			byIdentity[proposal.IssueID] = make(map[int]bool)
		}

		byPage[proposal.Page][proposal.IssueID] = true
		byIdentity[proposal.IssueID][proposal.Page] = true
	}

	for i := range merged {
		proposal := &merged[i]

		if proposal.IssueID == "" ||
			proposal.State == ProposalStateRejected ||
			proposal.State == ProposalStateUnmatched {
			continue
		}

		if len(byPage[proposal.Page]) > 1 ||
			len(byIdentity[proposal.IssueID]) > 1 {
			markNumberedMergeConflict(proposal)
		}
	}

	sort.SliceStable(merged, func(i, j int) bool {
		if merged[i].Page != merged[j].Page {
			return merged[i].Page < merged[j].Page
		}

		return merged[i].IssueID < merged[j].IssueID
	})

	// Do not silently discard competing evidence.
	if len(merged) > MaxCandidates*4 {
		return selection
	}

	markNumberedSequencePreferences(merged, numbered)
	selection.IssueProposals = merged
	selection.BoundaryProposals = InferBoundaries(selection)

	return selection
}

func markNumberedMergeConflict(proposal *IssueProposal) {
	proposal.Ambiguous = true
	proposal.ReviewRequired = true
	proposal.Status = "review_required"
	proposal.State = ProposalStateAmbiguous

	proposal.Confidence = min(proposal.Confidence, .40)
	proposal.IdentityConfidence = min(
		proposal.IdentityConfidence, .40,
	)

	if !hasNumberedEvidenceMarker(
		proposal.Evidence, "numbered_merge_conflict",
	) {
		proposal.Evidence = append(
			append([]ProposalEvidence(nil), proposal.Evidence...),
			ProposalEvidence{
				Kind:   "numbered_merge_conflict",
				Detail: "Competing issue identity or physical location",
				Weight: 0,
			},
		)
	}
}

// hasNumberedEvidenceMarker checks informational evidence
// independently of its contribution to recognition confidence.
func hasNumberedEvidenceMarker(evidence []ProposalEvidence, kind string) bool {
	for _, item := range evidence {
		if item.Kind == kind {
			return true
		}
	}

	return false
}
