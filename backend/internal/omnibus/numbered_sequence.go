package omnibus

import "strconv"

// markNumberedSequencePreferences identifies preferred review
// candidates without accepting identities or physical boundaries.
func markNumberedSequencePreferences(
	merged []IssueProposal,
	numbered []IssueProposal,
) {
	byID := make(map[string]int)
	byPage := make(map[int]int)

	for _, p := range numbered {
		byID[p.IssueID]++
		byPage[p.Page]++
	}

	reliable := func(p IssueProposal) bool {
		return p.IssueID != "" &&
			p.Series != "" &&
			!p.Ambiguous &&
			p.State == ProposalStateProbable &&
			p.IdentityConfidence >= .70 &&
			byID[p.IssueID] == 1 &&
			byPage[p.Page] == 1 &&
			(hasNumberedEvidenceMarker(
				p.Evidence, "numbered_corner_ocr",
			) || hasNumberedEvidenceMarker(
				p.Evidence, "numbered_gap_recovery",
			))
	}

	for i := range merged {
		p := &merged[i]

		if !p.Ambiguous ||
			p.State != ProposalStateAmbiguous {
			continue
		}

		number, err := strconv.Atoi(p.Number)
		if err != nil || number < 1 {
			continue
		}

		supported := false
		anchors := make([]IssueProposal, 0, 8)

		for _, anchor := range numbered {
			if !reliable(anchor) ||
				anchor.Series != p.Series {
				continue
			}

			if anchor.IssueID == p.IssueID {
				supported = anchor.Page == p.Page
				continue
			}

			n, err := strconv.Atoi(anchor.Number)
			if err != nil || n == number ||
				n < number-4 || n > number+4 {
				continue
			}

			anchors = append(anchors, anchor)
		}

		if !supported || len(anchors) < 2 {
			continue
		}

		consistent := func(page int) bool {
			for _, anchor := range anchors {
				n, _ := strconv.Atoi(anchor.Number)

				if (n < number && anchor.Page >= page) ||
					(n > number && anchor.Page <= page) {
					return false
				}
			}

			return true
		}

		if !consistent(p.Page) {
			continue
		}

		alternatives := 0
		unresolved := false

		for _, other := range merged {
			if other.State == ProposalStateRejected ||
				other.State == ProposalStateUnmatched {
				continue
			}

			if other.Page == p.Page &&
				other.IssueID != p.IssueID &&
				other.IssueID != "" {
				unresolved = true
				break
			}

			if other.IssueID != p.IssueID ||
				other.Page == p.Page {
				continue
			}

			alternatives++

			if consistent(other.Page) {
				unresolved = true
				break
			}
		}

		if unresolved || alternatives == 0 {
			continue
		}

		if !hasNumberedEvidenceMarker(
			p.Evidence, "numbered_sequence_preferred",
		) {
			p.Evidence = append(
				append([]ProposalEvidence(nil), p.Evidence...),
				ProposalEvidence{
					Kind:   "numbered_sequence_preferred",
					Detail: "Unique numbered OCR supported by nearby issue sequence; review required",
					Weight: 0,
				},
			)
		}
	}
}
