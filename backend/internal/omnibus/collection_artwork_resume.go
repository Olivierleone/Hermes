package omnibus

import (
	"context"
	"fmt"
	"reflect"
)

const CollectionArtworkRecoveryVersion = "collection-artwork-v1"

// CollectionArtworkCheckpoint preserves completed page observations.
// It contains no verified issue assignments.
type CollectionArtworkCheckpoint struct {
	Version  string                   `json:"version"`
	MetronID int                      `json:"metronId"`
	Gap      NumberedGap              `json:"gap"`
	Next     int                      `json:"next"`
	Evidence []CollectionArtworkPage  `json:"evidence"`
	Complete bool                     `json:"complete"`
	Result   *CollectionArtworkResult `json:"result,omitempty"`
}

func NewCollectionArtworkCheckpoint(
	metronID int,
	gap NumberedGap,
) (*CollectionArtworkCheckpoint, error) {
	state := &CollectionArtworkCheckpoint{
		Version:  CollectionArtworkRecoveryVersion,
		MetronID: metronID,
		Gap:      gap,
	}

	if err := state.Validate(); err != nil {
		return nil, err
	}

	return state, nil
}

func (s *CollectionArtworkCheckpoint) Validate() error {
	if s == nil ||
		s.Version != CollectionArtworkRecoveryVersion ||
		s.MetronID < 1 {
		return ErrLimit
	}

	if s.Gap.FirstPage < 1 ||
		s.Gap.LastPage > MaxPages ||
		s.Gap.FirstPage > s.Gap.LastPage ||
		s.Gap.PredictedPage < s.Gap.FirstPage ||
		s.Gap.PredictedPage > s.Gap.LastPage ||
		s.Gap.LastPage-s.Gap.FirstPage > 200 {
		return ErrLimit
	}

	pages := NumberedGapSearchOrder(
		s.Gap, CollectionArtworkSearchLimit,
	)

	if len(pages) == 0 ||
		s.Next < 0 ||
		s.Next > len(pages) ||
		len(s.Evidence) != s.Next {
		return ErrLimit
	}

	for i, evidence := range s.Evidence {
		global := evidence.GlobalMatch

		if evidence.Page != pages[i] ||
			global.Page != evidence.Page ||
			evidence.TargetDistance < 0 ||
			evidence.TargetDistance > 64 ||
			global.MetronID < 1 ||
			global.Distance < 0 ||
			global.Distance > 64 ||
			global.Gap < 0 ||
			global.Distance+global.Gap > 64 ||
			evidence.TargetDistance < global.Distance {
			return ErrLimit
		}

		if global.MetronID == s.MetronID &&
			evidence.TargetDistance != global.Distance {
			return ErrLimit
		}

		accepted := global.Distance <= ArtworkMaxDistance &&
			global.Gap >= ArtworkMinGap

		if global.Accepted != accepted {
			return ErrLimit
		}
	}

	if s.Complete != (s.Next == len(pages)) {
		return ErrLimit
	}

	if s.Complete {
		expected := s.rankedResult()

		if s.Result == nil ||
			!reflect.DeepEqual(expected, *s.Result) {
			return ErrLimit
		}
	} else if s.Result != nil {
		return ErrLimit
	}

	return nil
}

func (s *CollectionArtworkCheckpoint) rankedResult() CollectionArtworkResult {
	// Ranking sorts its evidence. Copy the slice to preserve
	// checkpoint search order.
	evidence := append(
		[]CollectionArtworkPage(nil),
		s.Evidence...,
	)

	return rankCollectionArtworkEvidence(
		CollectionArtworkResult{
			MetronID:  s.MetronID,
			Predicted: s.Gap.PredictedPage,
			Checked:   s.Next,
			Status:    "unresolved",
			Evidence:  evidence,
		},
	)
}

// AdvanceCollectionArtwork processes at most one page.
//
// The caller owns checkpoint persistence, archive authorization,
// reference identity validation and scheduling.
func AdvanceCollectionArtwork(
	ctx context.Context,
	state *CollectionArtworkCheckpoint,
	matcher *ArtworkMatcher,
	loader ArtworkPageLoader,
	readerBusy func() bool,
) error {
	if err := state.Validate(); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if state.Complete {
		return nil
	}

	if matcher == nil || loader == nil {
		return fmt.Errorf("invalid recovery inputs")
	}

	if readerBusy != nil && readerBusy() {
		return nil
	}

	pages := NumberedGapSearchOrder(
		state.Gap, CollectionArtworkSearchLimit,
	)

	page := pages[state.Next]

	img, err := loader(ctx, page)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	hashes, err := NativeArtworkHashes(img)
	if err != nil {
		return err
	}

	distance, err := matcher.TargetDistance(
		state.MetronID, hashes,
	)
	if err != nil {
		return err
	}

	global, err := matcher.MatchHashes(page, hashes)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	// No checkpoint progress is recorded until the entire
	// page observation has completed successfully.
	state.Evidence = append(
		state.Evidence,
		CollectionArtworkPage{
			Page:           page,
			TargetDistance: distance,
			GlobalMatch:    global,
		},
	)

	state.Next++

	if state.Next == len(pages) {
		state.Complete = true
		result := state.rankedResult()
		state.Result = &result
	}

	return nil
}
