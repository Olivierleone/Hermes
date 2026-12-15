package omnibus

import (
	"strconv"
	"strings"
)

func numberedReferenceNumber(number string) string {
	number = strings.TrimSpace(number)

	if number == "½" {
		return "1/2"
	}

	return number
}

// NumberedCollectionEligible conservatively restricts numbered
// recovery to references from one identifiable series and run.
func NumberedCollectionEligible(refs []IssueReference) bool {
	if len(refs) < 3 || len(refs) > 2000 {
		return false
	}

	first := refs[0]

	if strings.TrimSpace(first.Series) == "" ||
		(first.StartYear == nil && first.RunVolume == nil) {
		return false
	}

	numbers := make(map[string]bool)
	identities := make(map[string]bool)

	for _, ref := range refs {
		if ref.ID == "" ||
			identities[ref.ID] ||
			ref.VariantOfID != "" ||
			!strings.EqualFold(
				strings.TrimSpace(first.Series),
				strings.TrimSpace(ref.Series),
			) ||
			!strings.EqualFold(first.Publisher, ref.Publisher) ||
			!sameNumberedRunValue(first.StartYear, ref.StartYear) ||
			!sameNumberedRunValue(first.RunVolume, ref.RunVolume) {
			return false
		}

		number := numberedReferenceNumber(ref.Number)

		if number == "" || numbers[number] {
			return false
		}

		numbers[number] = true
		identities[ref.ID] = true
	}

	return true
}

func sameNumberedRunValue(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

// PrepareNumberedRecovery transitions completed candidate
// recognition into bounded, catalog-constrained gap recovery.
func PrepareNumberedRecovery(
	state *NumberedRecognitionState,
	candidates []Candidate,
	refs []IssueReference,
) error {
	if err := state.Validate(len(candidates)); err != nil {
		return err
	}

	if state.Status != "recognizing" ||
		state.Next != len(candidates) {
		return ErrLimit
	}

	if !NumberedCollectionEligible(refs) {
		state.Status = "unavailable"
		return nil
	}

	allowed := make(map[string]bool)

	for _, ref := range refs {
		allowed[numberedReferenceNumber(ref.Number)] = true
	}

	occurrences := make(map[string]int)

	for index, observation := range state.Observations {
		if observation.Page != candidates[index].Page {
			return ErrLimit
		}

		if observation.Status == "review_required" {
			occurrences[observation.Number]++
		}
	}

	var anchors []NumberedAnchor

	for _, observation := range state.Observations {
		if observation.Status != "review_required" ||
			occurrences[observation.Number] != 1 ||
			!allowed[observation.Number] ||
			!(observation.Confidence >= .90 &&
				observation.Confidence <= 1) {
			continue
		}

		number, err := strconv.Atoi(observation.Number)

		if err != nil || number < 1 {
			continue
		}

		anchors = append(anchors, NumberedAnchor{
			Issue:      number,
			Page:       observation.Page,
			Confidence: observation.Confidence,
		})
	}

	var gaps []NumberedGap
	planned := make(map[int]bool)

	for _, gap := range PlanNumberedGaps(anchors) {
		number := strconv.Itoa(gap.Issue)

		if allowed[number] &&
			occurrences[number] == 0 &&
			!planned[gap.Issue] {
			gaps = append(gaps, gap)
			planned[gap.Issue] = true
		}
	}

	if len(gaps) > MaxCandidates {
		return ErrLimit
	}

	state.Gaps = gaps
	state.NextGap = 0
	state.NextSearch = 0
	state.Status = "recovering"

	if len(gaps) == 0 {
		finishNumberedRecovery(state)
	}

	return nil
}
