package omnibus

import (
	"context"
	"math"
	"strings"

	"hermes/internal/archive"
)

// RecognizeNumberedCandidate processes one candidate using
// bounded hybrid OCR and catalog-constrained number matching.
func RecognizeNumberedCandidate(
	ctx context.Context,
	book archive.Book,
	provider OCRProvider,
	candidate Candidate,
	references []IssueReference,
	busy func() bool,
) (NumberedObservation, error) {
	observation := NumberedObservation{
		Page:   candidate.Page,
		Status: "unmatched",
	}

	if provider == nil {
		return observation, ErrOCRUnavailable
	}

	if candidate.Page < 1 ||
		candidate.Page > book.PageCount() ||
		candidate.Page > MaxPages {
		return observation, ErrLimit
	}

	if err := ctx.Err(); err != nil {
		return observation, err
	}

	if busy != nil && busy() {
		return observation, ErrDeferred
	}

	allowed := make(map[string]int)

	for _, reference := range references {
		number := strings.TrimSpace(reference.Number)

		if number == "½" {
			number = "1/2"
		}

		if number != "" {
			allowed[number]++
		}
	}

	if len(allowed) == 0 {
		return observation, nil
	}

	data, err := readOCRPage(ctx, book, candidate.Page)
	if err != nil {
		return observation, err
	}

	for _, prepare := range []func([]byte) ([][]byte, error){
		prepareNumberedOCRPayloads,
		prepareNumberedFallbackPayloads,
	} {
		if err := ctx.Err(); err != nil {
			return observation, err
		}

		if busy != nil && busy() {
			return observation, ErrDeferred
		}

		payloads, err := prepare(data)
		if err != nil {
			return observation, err
		}

		matches := make(map[string]float64)

		for _, payload := range payloads {
			if err := ctx.Err(); err != nil {
				return observation, err
			}

			if busy != nil && busy() {
				return observation, ErrDeferred
			}

			result, err := recognizeWithPriority(
				ctx, busy,
				func(callContext context.Context) (OCRResult, error) {
					return provider.Recognize(
						callContext,
						OCRRequest{
							Page:    candidate.Page,
							Signals: candidate.Signals,
							Image:   payload,
						},
					)
				},
			)

			if err != nil {
				return observation, err
			}

			for _, box := range result.Boxes {
				number := strings.TrimSpace(box.Text)

				if number == "½" {
					number = "1/2"
				}

				if math.IsNaN(box.Confidence) ||
					box.Confidence < .90 ||
					box.Confidence > 1 ||
					allowed[number] == 0 {
					continue
				}

				if box.Confidence > matches[number] {
					matches[number] = box.Confidence
				}
			}
		}

		if len(matches) > 1 {
			observation.Status = "ambiguous"
			return observation, nil
		}

		for number, confidence := range matches {
			if allowed[number] != 1 {
				observation.Status = "ambiguous"
				return observation, nil
			}

			observation.Number = number
			observation.Confidence = confidence
			observation.Status = "review_required"

			return observation, nil
		}
	}

	return observation, nil
}
