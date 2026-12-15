package omnibus

import (
	"fmt"
	"sort"
	"strconv"
)

// NumberedIssueProposals converts recognition observations into
// catalog-constrained, review-only identity proposals.
func NumberedIssueProposals(
	state *NumberedRecognitionState,
	refs []IssueReference,
) []IssueProposal {
	if state == nil ||
		!NumberedCollectionEligible(refs) ||
		(state.Status != "complete" &&
			state.Status != "partial") {
		return nil
	}

	if state.Validate(state.Next) != nil {
		return nil
	}

	byNumber := make(map[string]IssueReference)

	for _, ref := range refs {
		byNumber[numberedReferenceNumber(ref.Number)] = ref
	}

	var proposals []IssueProposal

	add := func(
		number string,
		page int,
		confidence float64,
		kind string,
		minimum float64,
	) {
		ref, ok := byNumber[number]

		if !ok ||
			page < 1 ||
			page > MaxPages ||
			!(confidence >= minimum && confidence <= 1) {
			return
		}

		proposals = append(proposals, IssueProposal{
			Page:            page,
			IssueID:         ref.ID,
			Series:          ref.Series,
			Number:          ref.Number,
			NumberKind:      ref.NumberKind,
			Publisher:       ref.Publisher,
			StartYear:       ref.StartYear,
			RunVolume:       ref.RunVolume,
			PublicationYear: ref.PublicationYear,
			ReferenceURL:    ref.ReferenceURL,

			// OCR confidence is evidence, not calibrated
			// canonical identity or boundary confidence.
			Confidence:         .70,
			IdentityConfidence: .70,
			CoverConfidence:    0,

			ReviewRequired: true,
			Status:         "review_required",
			State:          ProposalStateProbable,

			Evidence: []ProposalEvidence{
				{
					Kind: kind,
					Detail: fmt.Sprintf(
						"number:%s ocr_confidence:%.4f",
						number, confidence,
					),
					Weight: .70,
				},
			},
		})
	}

	for _, observation := range state.Observations {
		if observation.Status == "review_required" {
			add(
				observation.Number,
				observation.Page,
				observation.Confidence,
				"numbered_corner_ocr",
				.90,
			)
		}
	}

	for _, recovery := range state.Recoveries {
		if recovery.Status == "review_required" {
			add(
				strconv.Itoa(recovery.Issue),
				recovery.Page,
				recovery.Confidence,
				"numbered_gap_recovery",
				.97,
			)
		}
	}

	byPage := make(map[int]int)
	byID := make(map[string]int)

	for _, proposal := range proposals {
		byPage[proposal.Page]++
		byID[proposal.IssueID]++
	}

	for i := range proposals {
		proposal := &proposals[i]

		if byPage[proposal.Page] > 1 ||
			byID[proposal.IssueID] > 1 {
			proposal.Ambiguous = true
			proposal.State = ProposalStateAmbiguous
			proposal.Confidence = .40
			proposal.IdentityConfidence = .40

			proposal.Evidence = append(
				proposal.Evidence,
				ProposalEvidence{
					Kind:   "numbered_identity_conflict",
					Detail: "Multiple competing locations or identities",
					Weight: 0,
				},
			)
		}
	}

	sort.SliceStable(proposals, func(i, j int) bool {
		return proposals[i].Page < proposals[j].Page
	})

	return proposals
}
