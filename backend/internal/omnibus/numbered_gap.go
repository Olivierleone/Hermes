package omnibus

import "sort"

// NumberedAnchor represents a recognized issue-number hint.
// It does not establish canonical issue identity.
type NumberedAnchor struct {
	Issue      int
	Page       int
	Confidence float64
}

type NumberedGap struct {
	Issue         int
	FirstPage     int
	LastPage      int
	PredictedPage int
}

func PlanNumberedGaps(anchors []NumberedAnchor) []NumberedGap {
	ordered := append([]NumberedAnchor(nil), anchors...)

	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].Page < ordered[j].Page
	})

	var gaps []NumberedGap

	for i := 1; i < len(ordered); i++ {
		left := ordered[i-1]
		right := ordered[i]

		if left.Confidence < .90 ||
			right.Confidence < .90 ||
			left.Issue < 1 ||
			left.Page < 1 ||
			right.Page > MaxPages {
			continue
		}

		difference := right.Issue - left.Issue
		distance := right.Page - left.Page

		// Reject reversed numbering, implausible sequences,
		// and excessively large recovery intervals.
		if difference < 2 ||
			difference > 5 ||
			distance < difference ||
			distance > 200 {
			continue
		}

		for issue := left.Issue + 1; issue < right.Issue; issue++ {
			offset := issue - left.Issue

			predicted := left.Page +
				distance*offset/difference

			gaps = append(gaps, NumberedGap{
				Issue:         issue,
				FirstPage:     left.Page + 1,
				LastPage:      right.Page - 1,
				PredictedPage: predicted,
			})
		}
	}

	return gaps
}

// NumberedGapSearchOrder checks likely pages first
// and limits the amount of recovery work per gap.
func NumberedGapSearchOrder(gap NumberedGap, limit int) []int {
	if limit < 1 ||
		gap.FirstPage < 1 ||
		gap.LastPage > MaxPages ||
		gap.FirstPage > gap.LastPage {
		return nil
	}

	limit = min(limit, 32)

	pages := make([]int, 0, limit)

	for distance := 0; distance <= gap.LastPage-gap.FirstPage; distance++ {
		left := gap.PredictedPage - distance
		right := gap.PredictedPage + distance

		if left >= gap.FirstPage && left <= gap.LastPage {
			pages = append(pages, left)

			if len(pages) >= limit {
				break
			}
		}

		if distance > 0 &&
			right >= gap.FirstPage &&
			right <= gap.LastPage {
			pages = append(pages, right)

			if len(pages) >= limit {
				break
			}
		}
	}

	return pages
}
