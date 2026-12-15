package omnibus

import "context"

import "hermes/internal/archive"

const NumberedRecoverySearchLimit = 8

// AdvanceNumberedRecovery commits at most one searched page.
// Interrupted operations never advance the checkpoint.
func AdvanceNumberedRecovery(
	ctx context.Context,
	book archive.Book,
	provider OCRProvider,
	state *NumberedRecognitionState,
	busy func() bool,
) error {
	if state == nil {
		return ErrLimit
	}

	if err := state.Validate(state.Next); err != nil {
		return err
	}

	if state.Status != "recovering" {
		return ErrLimit
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if busy != nil && busy() {
		return ErrDeferred
	}

	if state.NextGap == len(state.Gaps) {
		finishNumberedRecovery(state)
		return nil
	}

	gap := state.Gaps[state.NextGap]

	if gap.Issue < 1 ||
		gap.FirstPage < 1 ||
		gap.LastPage > book.PageCount() ||
		gap.PredictedPage < gap.FirstPage ||
		gap.PredictedPage > gap.LastPage {
		return ErrLimit
	}

	pages := NumberedGapSearchOrder(
		gap,
		NumberedRecoverySearchLimit,
	)

	if state.NextSearch >= len(pages) {
		return ErrLimit
	}

	result, err := CheckNumberedRecoveryPage(
		ctx,
		book,
		provider,
		gap.Issue,
		pages[state.NextSearch],
		busy,
	)

	if err != nil {
		return err
	}

	state.NextSearch++

	if result.Status == "review_required" ||
		state.NextSearch == len(pages) {

		result.Checked = state.NextSearch

		state.Recoveries = append(
			state.Recoveries, result,
		)

		state.NextGap++
		state.NextSearch = 0
	}

	if state.NextGap == len(state.Gaps) {
		finishNumberedRecovery(state)
	}

	return nil
}

func finishNumberedRecovery(state *NumberedRecognitionState) {
	state.Status = "complete"

	if state.Failed > 0 {
		state.Status = "partial"
	}

	for _, recovery := range state.Recoveries {
		if recovery.Status != "review_required" {
			state.Status = "partial"
			break
		}
	}
}
