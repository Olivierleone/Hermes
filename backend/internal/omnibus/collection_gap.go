package omnibus

import "math"

const CollectionGapVersion = "collection-gap-v1"

type CollectionAnchor struct {
	IssueID    string
	Page       int
	Confidence float64
}

type CollectionGap struct {
	Reference     IssueReference
	FirstPage     int
	LastPage      int
	PredictedPage int
}

// PlanCollectionGaps adapts the existing numbered gap planner
// to ordered collection positions rather than printed numbers.
//
// Anchors must originate from independently supported recognition.
// Collection order alone never establishes an issue identity.
func PlanCollectionGaps(
	anchors []CollectionAnchor,
	refs []IssueReference,
) []CollectionGap {
	if len(refs) < 3 || len(refs) > 2000 ||
		len(anchors) > MaxCandidates {
		return nil
	}

	byID := make(map[string]IssueReference)
	byPosition := make(map[int]IssueReference)

	for _, ref := range refs {
		if ref.ID == "" ||
			ref.Position < 1 ||
			ref.Position > 2000 ||
			ref.VariantOfID != "" ||
			ref.CollectionRole == "cover_only" {
			return nil
		}

		if _, exists := byID[ref.ID]; exists {
			return nil
		}

		if _, exists := byPosition[ref.Position]; exists {
			return nil
		}

		byID[ref.ID] = ref
		byPosition[ref.Position] = ref
	}

	seenID := make(map[string]bool)
	seenPage := make(map[int]bool)

	var numbered []NumberedAnchor

	for _, anchor := range anchors {
		ref, exists := byID[anchor.IssueID]

		if !exists ||
			anchor.Page < 1 ||
			anchor.Page > MaxPages ||
			math.IsNaN(anchor.Confidence) ||
			anchor.Confidence < .90 ||
			anchor.Confidence > 1 {
			return nil
		}

		if seenID[anchor.IssueID] ||
			seenPage[anchor.Page] {
			return nil
		}

		seenID[anchor.IssueID] = true
		seenPage[anchor.Page] = true

		numbered = append(numbered, NumberedAnchor{
			Issue:      ref.Position,
			Page:       anchor.Page,
			Confidence: anchor.Confidence,
		})
	}

	var gaps []CollectionGap

	for _, gap := range PlanNumberedGaps(numbered) {
		ref, exists := byPosition[gap.Issue]

		if !exists || seenID[ref.ID] {
			continue
		}

		gaps = append(gaps, CollectionGap{
			Reference:     ref,
			FirstPage:     gap.FirstPage,
			LastPage:      gap.LastPage,
			PredictedPage: gap.PredictedPage,
		})
	}

	return gaps
}

// CollectionGapSearchOrder reuses the existing bounded
// midpoint-first recovery implementation.
func CollectionGapSearchOrder(
	gap CollectionGap,
	limit int,
) []int {
	return NumberedGapSearchOrder(NumberedGap{
		Issue:         gap.Reference.Position,
		FirstPage:     gap.FirstPage,
		LastPage:      gap.LastPage,
		PredictedPage: gap.PredictedPage,
	}, limit)
}
