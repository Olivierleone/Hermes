package omnibus

import (
	"math"
	"strconv"
	"strings"
)

// NumberedAnchorFromOCR accepts numeric OCR evidence only
// when it uniquely matches an issue in the supplied reference set.
// The result remains a recognition hint, not a verified identity.
func NumberedAnchorFromOCR(
	page int,
	result OCRResult,
	references []IssueReference,
) (NumberedAnchor, bool) {
	if page < 1 || page > MaxPages || len(references) == 0 {
		return NumberedAnchor{}, false
	}

	numbers := make(map[int]int)

	for _, ref := range references {
		number, err := strconv.Atoi(strings.TrimSpace(ref.Number))

		if err == nil && number > 0 {
			numbers[number]++
		}
	}

	anchor := NumberedAnchor{}
	found := false

	for _, box := range result.Boxes {
		if math.IsNaN(box.Confidence) ||
			box.Confidence < .90 ||
			box.Confidence > 1 {
			continue
		}

		number, err := strconv.Atoi(strings.TrimSpace(box.Text))

		if err != nil || number < 1 || numbers[number] != 1 {
			continue
		}

		if found && anchor.Issue != number {
			// Conflicting numeric evidence must remain unresolved.
			return NumberedAnchor{}, false
		}

		if !found || box.Confidence > anchor.Confidence {
			anchor = NumberedAnchor{
				Issue:      number,
				Page:       page,
				Confidence: box.Confidence,
			}
		}

		found = true
	}

	return anchor, found
}
