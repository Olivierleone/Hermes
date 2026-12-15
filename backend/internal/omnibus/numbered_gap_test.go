package omnibus

import "testing"

func TestPlanNumberedGaps(t *testing.T) {
	anchors := []NumberedAnchor{
		{8, 177, .99},
		{10, 219, .99},
		{14, 304, .99},
		{16, 348, .99},
		{27, 585, .99},
		{29, 623, .99},
	}

	gaps := PlanNumberedGaps(anchors)

	expected := map[int]int{
		9:  198,
		15: 326,
		28: 604,
	}

	found := 0

	for _, gap := range gaps {
		if page, ok := expected[gap.Issue]; ok {
			if gap.PredictedPage != page {
				t.Fatalf("Issue %d: wrong prediction", gap.Issue)
			}

			found++

			order := NumberedGapSearchOrder(gap, 8)

			if len(order) != 8 || order[0] != page {
				t.Fatal("Invalid search order", order)
			}

			t.Logf(
				"Issue #%d | predicted page %d | search order %v",
				gap.Issue, page, order,
			)
		}
	}

	if found != len(expected) {
		t.Fatal("Expected gaps were not predicted")
	}
}
