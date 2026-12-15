package omnibus

import (
	"context"
	"strconv"
	"strings"

	"hermes/internal/archive"
)

type NumberedRecovery struct {
	Issue      int     `json:"issue"`
	Page       int     `json:"page"`
	Confidence float64 `json:"confidence"`
	Checked    int     `json:"checked"`
	Status     string  `json:"status"`
}

// RecoverNumberedGap searches a bounded interval.
// Recovered numbers remain review-only evidence.
func RecoverNumberedGap(
	ctx context.Context,
	book archive.Book,
	provider OCRProvider,
	gap NumberedGap,
	busy func() bool,
	limit int,
) (NumberedRecovery, error) {
	result := NumberedRecovery{
		Issue:  gap.Issue,
		Status: "unresolved",
	}

	if provider == nil {
		return result, ErrOCRUnavailable
	}

	if gap.Issue < 1 ||
		gap.FirstPage < 1 ||
		gap.LastPage > book.PageCount() ||
		gap.PredictedPage < gap.FirstPage ||
		gap.PredictedPage > gap.LastPage {
		return result, ErrLimit
	}

	expected := strconv.Itoa(gap.Issue)

	for _, page := range NumberedGapSearchOrder(gap, limit) {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if busy != nil && busy() {
			return result, ErrDeferred
		}

		data, err := readOCRPage(ctx, book, page)
		if err != nil {
			return result, err
		}

		result.Checked++

		for _, prepare := range []func([]byte) ([][]byte, error){
			prepareNumberedOCRPayloads,
			prepareNumberedFallbackPayloads,
		} {
			if err := ctx.Err(); err != nil {
				return result, err
			}

			if busy != nil && busy() {
				return result, ErrDeferred
			}

			payloads, err := prepare(data)
			if err != nil {
				return result, err
			}

			for _, payload := range payloads {
				if busy != nil && busy() {
					return result, ErrDeferred
				}

				recognition, err := recognizeWithPriority(
					ctx, busy,
					func(callContext context.Context) (OCRResult, error) {
						return provider.Recognize(
							callContext,
							OCRRequest{
								Page:  page,
								Image: payload,
							},
						)
					},
				)

				if err != nil {
					return result, err
				}

				for _, box := range recognition.Boxes {
					if strings.TrimSpace(box.Text) == expected &&
						box.Confidence >= .97 &&
						box.Confidence <= 1 {
						result.Page = page
						result.Confidence = box.Confidence
						result.Status = "review_required"

						return result, nil
					}
				}
			}
		}
	}

	return result, nil
}
