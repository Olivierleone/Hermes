package omnibus

import (
	"context"
	"time"

	"hermes/internal/archive"
)

// ScanNumberedRecognition advances a bounded, resumable
// recognition job without publishing canonical identities.
func ScanNumberedRecognition(
	ctx context.Context,
	book archive.Book,
	state *NumberedRecognitionState,
	candidates []Candidate,
	refs []IssueReference,
	provider OCRProvider,
	busy func() bool,
	budget time.Duration,
) (*NumberedRecognitionState, error) {
	if state == nil {
		state = NewNumberedRecognitionState()
	}

	if err := state.Validate(len(candidates)); err != nil {
		return state, err
	}

	switch state.Status {
	case "complete", "partial", "unavailable":
		return state, nil
	}

	if err := ctx.Err(); err != nil {
		return state, err
	}

	if busy != nil && busy() {
		return state, ErrDeferred
	}

	if provider == nil || !NumberedCollectionEligible(refs) {
		state.Status = "unavailable"
		return state, nil
	}

	if budget <= 0 {
		return state, ErrDeferred
	}

	started := time.Now()

	for {
		if err := ctx.Err(); err != nil {
			return state, err
		}

		if busy != nil && busy() {
			return state, ErrDeferred
		}

		if time.Since(started) >= budget {
			return state, ErrDeferred
		}

		switch state.Status {
		case "pending", "recognizing":
			if state.Next < len(candidates) {
				err := AdvanceNumberedCandidate(
					ctx,
					book,
					provider,
					candidates,
					refs,
					state,
					busy,
				)

				if err != nil {
					return state, err
				}

				continue
			}

			state.Status = "recognizing"

			if err := PrepareNumberedRecovery(
				state, candidates, refs,
			); err != nil {
				return state, err
			}

		case "recovering":
			if err := AdvanceNumberedRecovery(
				ctx,
				book,
				provider,
				state,
				busy,
			); err != nil {
				return state, err
			}

		case "complete", "partial", "unavailable":
			return state, nil

		default:
			return state, ErrLimit
		}
	}
}
