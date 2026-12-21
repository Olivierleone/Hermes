package omnibus

import (
	"strconv"
	"testing"
)

func sequenceTestProposal(number, page int) IssueProposal {
	p := mergeTestProposal(strconv.Itoa(number), page)
	p.Number = strconv.Itoa(number)
	p.Series = "Test Series"
	return p
}

func sequenceTestAnchor(number, page int) IssueProposal {
	p := sequenceTestProposal(number, page)
	p.Evidence = []ProposalEvidence{
		{Kind: "numbered_corner_ocr", Weight: .70},
	}
	return p
}

func TestNumberedSequencePreferences(t *testing.T) {
	numbered := []IssueProposal{
		sequenceTestAnchor(1, 4),
		sequenceTestAnchor(2, 50),
		sequenceTestAnchor(3, 73),
		sequenceTestAnchor(4, 94),
		sequenceTestAnchor(5, 115),
		sequenceTestAnchor(6, 135),
		sequenceTestAnchor(7, 158),
		sequenceTestAnchor(8, 177),
		sequenceTestAnchor(9, 198),
	}

	existing := append([]IssueProposal(nil), numbered...)
	existing = append(existing,
		sequenceTestProposal(1, 862),
		sequenceTestProposal(2, 862),
		sequenceTestProposal(7, 799),
	)

	result := MergeNumberedEvidence(
		Selection{IssueProposals: existing},
		numbered,
	)

	expected := map[string]int{
		"1": 4,
		"2": 50,
		"7": 158,
	}

	found := 0

	for _, p := range result.IssueProposals {
		if !hasNumberedEvidenceMarker(
			p.Evidence, "numbered_sequence_preferred",
		) {
			continue
		}

		if expected[p.IssueID] != p.Page {
			t.Fatalf("Incorrect preference: %+v", p)
		}

		if !p.ReviewRequired || !p.Ambiguous ||
			p.State != ProposalStateAmbiguous {
			t.Fatal("Recognition safety state changed")
		}

		found++
		t.Logf("Issue #%s | preferred page %d | review required",
			p.Number, p.Page)
	}

	if found != len(expected) {
		t.Fatalf("Expected %d preferences, got %d",
			len(expected), found)
	}

	if len(result.IssueProposals) != len(existing) {
		t.Fatal("Competing evidence was discarded")
	}
}

func TestNumberedSequenceUnresolved(t *testing.T) {
	cases := []struct {
		name        string
		alternative int
		anchors     []IssueProposal
	}{
		{
			"two plausible locations",
			155,
			[]IssueProposal{
				sequenceTestAnchor(6, 135),
				sequenceTestAnchor(8, 177),
			},
		},
		{
			"insufficient anchors",
			799,
			[]IssueProposal{
				sequenceTestAnchor(6, 135),
			},
		},
		{
			"contradictory sequence",
			799,
			[]IssueProposal{
				sequenceTestAnchor(6, 170),
				sequenceTestAnchor(8, 177),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			numbered := append(
				[]IssueProposal{sequenceTestAnchor(7, 158)},
				tc.anchors...,
			)

			result := MergeNumberedEvidence(
				Selection{IssueProposals: []IssueProposal{
					sequenceTestProposal(7, 158),
					sequenceTestProposal(7, tc.alternative),
				}},
				numbered,
			)

			for _, p := range result.IssueProposals {
				if hasNumberedEvidenceMarker(
					p.Evidence, "numbered_sequence_preferred",
				) {
					t.Fatal("Unsafe preference generated", p)
				}
			}

			t.Log("Conflict safely preserved")
		})
	}
}

func TestNumberedSequenceSafety(t *testing.T) {
	cases := []string{
		"mixed series",
		"shared preferred page",
		"duplicate numbered location",
	}

	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			numbered := []IssueProposal{
				sequenceTestAnchor(6, 135),
				sequenceTestAnchor(7, 158),
				sequenceTestAnchor(8, 177),
			}

			existing := []IssueProposal{
				sequenceTestProposal(7, 158),
				sequenceTestProposal(7, 799),
			}

			switch name {
			case "mixed series":
				numbered[0].Series = "Other Series"
				numbered[2].Series = "Other Series"

			case "shared preferred page":
				existing = append(existing,
					sequenceTestProposal(20, 158),
				)

			case "duplicate numbered location":
				numbered = append(numbered,
					sequenceTestAnchor(7, 799),
				)
			}

			result := MergeNumberedEvidence(
				Selection{IssueProposals: existing},
				numbered,
			)

			for _, p := range result.IssueProposals {
				if hasNumberedEvidenceMarker(
					p.Evidence, "numbered_sequence_preferred",
				) {
					t.Fatal("Unsafe preference generated", p)
				}
			}

			t.Log("Safety constraint respected")
		})
	}
}
