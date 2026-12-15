package omnibus

import (
	"context"
	"errors"

	"hermes/internal/archive"
)

// AdvanceNumberedCandidate commits at most one candidate.
// Cancelled or deferred operations leave the cursor unchanged.
func AdvanceNumberedCandidate(
	ctx context.Context,
	book archive.Book,
	provider OCRProvider,
	candidates []Candidate,
	references []IssueReference,
	state *NumberedRecognitionState,
	busy func() bool,
) error {
	if err := state.Validate(len(candidates)); err != nil {
		return err
	}

	if state.Status != "pending" &&
		state.Status != "recognizing" {
		return ErrLimit
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if busy != nil && busy() {
		return ErrDeferred
	}

	if provider == nil || len(references) == 0 {
		state.Status = "unavailable"
		return nil
	}

	if state.Next == len(candidates) {
		return nil
	}

	observation, err := RecognizeNumberedCandidate(
		ctx,
		book,
		provider,
		candidates[state.Next],
		references,
		busy,
	)

	if err != nil {
		if errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) ||
			errors.Is(err, ErrDeferred) {
			return err
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if busy != nil && busy() {
			return ErrDeferred
		}

		observation = NumberedObservation{
			Page:   candidates[state.Next].Page,
			Status: "failed",
		}

		state.Failed++
	}

	state.Status = "recognizing"

	state.Observations = append(
		state.Observations,
		observation,
	)

	state.Next++

	return nil
}
