package omnibus

import (
	"context"
	"strconv"
	"strings"

	"hermes/internal/archive"
)

// CheckNumberedRecoveryPage examines one physical page.
// It does not advance a checkpoint or publish an identity.
func CheckNumberedRecoveryPage(
	ctx context.Context,
	book archive.Book,
	provider OCRProvider,
	issue int,
	page int,
	busy func() bool,
) (NumberedRecovery, error) {
	result := NumberedRecovery{
		Issue:  issue,
		Status: "unresolved",
	}

	if provider == nil {
		return result, ErrOCRUnavailable
	}

	if issue < 1 ||
		page < 1 ||
		page > book.PageCount() ||
		page > MaxPages {
		return result, ErrLimit
	}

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

	expected := strconv.Itoa(issue)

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
			if err := ctx.Err(); err != nil {
				return result, err
			}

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
					result.Checked = 1
					result.Status = "review_required"

					return result, nil
				}
			}
		}
	}

	result.Checked = 1

	return result, nil
}
