package omnibus

import "testing"

func mergeTestProposal(id string, page int) IssueProposal {
	return IssueProposal{
		IssueID:            id,
		Page:               page,
		Confidence:         .70,
		IdentityConfidence: .70,
		ReviewRequired:     true,
		Status:             "review_required",
		State:              ProposalStateProbable,
	}
}

func TestMergeNumberedEvidenceAgreement(t *testing.T) {
	existing := mergeTestProposal("issue-9", 198)

	incoming := mergeTestProposal("issue-9", 198)
	incoming.Evidence = []ProposalEvidence{
		{Kind: "numbered_corner_ocr", Weight: .70},
	}

	result := MergeNumberedEvidence(
		Selection{IssueProposals: []IssueProposal{existing}},
		[]IssueProposal{incoming},
	)

	if len(result.IssueProposals) != 1 {
		t.Fatal("Agreement produced duplicate proposals")
	}

	proposal := result.IssueProposals[0]

	if proposal.Ambiguous ||
		!proposal.ReviewRequired ||
		!hasNumberedEvidenceMarker(
			proposal.Evidence,
			"numbered_identity_agreement",
		) {
		t.Fatal("Agreement not retained", proposal)
	}

	t.Log("Matching evidence combined without duplicate identity.")
}

func TestMergeNumberedEvidenceConflicts(t *testing.T) {
	cases := []struct {
		name     string
		incoming IssueProposal
	}{
		{
			"different identity same page",
			mergeTestProposal("issue-10", 198),
		},
		{
			"same identity different page",
			mergeTestProposal("issue-9", 202),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := MergeNumberedEvidence(
				Selection{
					IssueProposals: []IssueProposal{
						mergeTestProposal("issue-9", 198),
					},
				},
				[]IssueProposal{tc.incoming},
			)

			if len(result.IssueProposals) != 2 {
				t.Fatal("Competing evidence discarded")
			}

			for _, proposal := range result.IssueProposals {
				if !proposal.Ambiguous ||
					!proposal.ReviewRequired ||
					proposal.State != ProposalStateAmbiguous {
					t.Fatal("Conflict not marked", proposal)
				}
			}
		})
	}
}

func TestMergeNumberedEvidenceNewIdentity(t *testing.T) {
	result := MergeNumberedEvidence(
		Selection{
			IssueProposals: []IssueProposal{
				mergeTestProposal("issue-8", 177),
			},
		},
		[]IssueProposal{
			mergeTestProposal("issue-9", 198),
		},
	)

	if len(result.IssueProposals) != 2 {
		t.Fatal("New identity not retained")
	}

	for _, proposal := range result.IssueProposals {
		if proposal.Ambiguous ||
			!proposal.ReviewRequired {
			t.Fatal("Unexpected proposal state", proposal)
		}
	}

	t.Log("Existing and newly recovered identities retained.")
}
