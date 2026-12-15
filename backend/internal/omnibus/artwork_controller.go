package omnibus

import (
	"context"
	"errors"
	"fmt"
	"image"
	"time"
)

type ArtworkPageLoader func(
	context.Context, int,
) (image.Image, error)

// ScanArtworkRecognition processes a bounded slice of artwork
// candidates. Completed observations survive interruption.
func ScanArtworkRecognition(
	ctx context.Context,
	state *ArtworkRecognitionState,
	candidates []Candidate,
	refs []MetronSeriesReference,
	load ArtworkPageLoader,
	busy func() bool,
	budget time.Duration,
) error {
	fingerprint, err := ArtworkReferenceFingerprint(refs)

	if err != nil {
		return err
	}

	if err := state.Validate(
		candidates, fingerprint,
	); err != nil {
		return err
	}

	if state.Status == "complete" ||
		state.Status == "partial" {
		return nil
	}

	if load == nil {
		return fmt.Errorf("artwork page loader unavailable")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if budget <= 0 || (busy != nil && busy()) {
		return ErrDeferred
	}

	matcher, err := NewArtworkMatcher(refs)

	if err != nil {
		return err
	}

	known := make(map[int]bool)

	for _, ref := range refs {
		known[ref.MetronID] = true
	}

	for _, observation := range state.Observations {
		if !known[observation.MetronID] {
			return fmt.Errorf(
				"artwork checkpoint contains unknown reference",
			)
		}
	}

	started := time.Now()

	for state.Next < len(candidates) {
		if err := ctx.Err(); err != nil {
			return err
		}

		if time.Since(started) >= budget ||
			(busy != nil && busy()) {
			return ErrDeferred
		}

		page := candidates[state.Next].Page

		state.Status = "processing"

		img, err := load(ctx, page)

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) ||
			errors.Is(err, ErrDeferred) {
			return err
		}

		if busy != nil && busy() {
			return ErrDeferred
		}

		var observation ArtworkObservation

		if err == nil {
			observation, err = matcher.MatchImage(page, img)
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err != nil {
			state.FailedPages = append(
				state.FailedPages, page,
			)
		} else {
			state.Observations = append(
				state.Observations, observation,
			)
		}

		state.Next++
		state.finish(len(candidates))

		if state.Next < len(candidates) &&
			busy != nil && busy() {
			return ErrDeferred
		}
	}

	state.finish(len(candidates))

	return nil
}
