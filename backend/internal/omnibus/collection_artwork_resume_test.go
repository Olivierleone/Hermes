package omnibus

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"reflect"
	"testing"
)

func collectionCheckpointFixture(t *testing.T) (
	*ArtworkMatcher,
	*CollectionArtworkCheckpoint,
	image.Image,
) {
	t.Helper()

	matcher, err := NewArtworkMatcher(
		[]MetronSeriesReference{
			{
				MetronID:  1,
				CoverHash: "0000000000000000",
			},
			{
				MetronID:  2,
				CoverHash: "ffffffffffffffff",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	state, err := NewCollectionArtworkCheckpoint(
		1,
		NumberedGap{
			Issue:         1,
			FirstPage:     10,
			LastPage:      25,
			PredictedPage: 17,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 180, 270))

	for y := 0; y < 270; y++ {
		for x := 0; x < 180; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(x),
				G: uint8(y % 256),
				B: uint8((x + y) % 256),
				A: 255,
			})
		}
	}

	return matcher, state, img
}

func TestCollectionArtworkCheckpointResume(t *testing.T) {
	matcher, state, img := collectionCheckpointFixture(t)

	var calls []int

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			calls = append(calls, page)
			return img, nil
		},
	)

	for i := 0; i < 3; i++ {
		if err := AdvanceCollectionArtwork(
			context.Background(),
			state, matcher, loader, nil,
		); err != nil {
			t.Fatal(err)
		}
	}

	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	var restored CollectionArtworkCheckpoint

	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}

	for !restored.Complete {
		if err := AdvanceCollectionArtwork(
			context.Background(),
			&restored, matcher, loader, nil,
		); err != nil {
			t.Fatal(err)
		}
	}

	expected := NumberedGapSearchOrder(
		restored.Gap, CollectionArtworkSearchLimit,
	)

	if !reflect.DeepEqual(calls, expected) {
		t.Fatalf("duplicate or missing work: %v", calls)
	}

	if restored.Next != 8 || restored.Result == nil {
		t.Fatal("recovery did not complete")
	}

	if err := restored.Validate(); err != nil {
		t.Fatal(err)
	}

	if err := AdvanceCollectionArtwork(
		context.Background(),
		&restored, matcher, loader, nil,
	); err != nil {
		t.Fatal(err)
	}

	if len(calls) != 8 {
		t.Fatal("completed checkpoint repeated work")
	}
}

func TestCollectionArtworkCheckpointBusy(t *testing.T) {
	matcher, state, img := collectionCheckpointFixture(t)

	calls := 0

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			calls++
			return img, nil
		},
	)

	err := AdvanceCollectionArtwork(
		context.Background(),
		state, matcher, loader,
		func() bool { return true },
	)

	if err != nil || calls != 0 || state.Next != 0 {
		t.Fatal("busy reader did not pause recovery")
	}
}

func TestCollectionArtworkCheckpointCancellation(t *testing.T) {
	matcher, state, img := collectionCheckpointFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			cancel()
			return img, nil
		},
	)

	err := AdvanceCollectionArtwork(
		ctx, state, matcher, loader, nil,
	)

	if !errors.Is(err, context.Canceled) ||
		state.Next != 0 ||
		len(state.Evidence) != 0 {
		t.Fatal("cancelled observation committed")
	}
}

func TestCollectionArtworkCheckpointFailure(t *testing.T) {
	matcher, state, _ := collectionCheckpointFixture(t)

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			return nil, errors.New("archive read failed")
		},
	)

	err := AdvanceCollectionArtwork(
		context.Background(),
		state, matcher, loader, nil,
	)

	if err == nil || state.Next != 0 ||
		len(state.Evidence) != 0 {
		t.Fatal("failed observation committed")
	}
}

func TestCollectionArtworkCheckpointInvalidState(t *testing.T) {
	_, state, _ := collectionCheckpointFixture(t)

	state.Next = 9

	if err := state.Validate(); err == nil {
		t.Fatal("invalid progress accepted")
	}

	state.Next = 0
	state.Complete = true

	if err := state.Validate(); err == nil {
		t.Fatal("premature completion accepted")
	}
}

func TestCollectionArtworkCheckpointParity(t *testing.T) {
	matcher, state, img := collectionCheckpointFixture(t)

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			return img, nil
		},
	)

	baseline, err := RankCollectionArtworkWindow(
		context.Background(),
		matcher, loader, state.MetronID, state.Gap,
	)

	if err != nil {
		t.Fatal(err)
	}

	for !state.Complete {
		if err := AdvanceCollectionArtwork(
			context.Background(),
			state, matcher, loader, nil,
		); err != nil {
			t.Fatal(err)
		}
	}

	if !reflect.DeepEqual(baseline, *state.Result) {
		t.Fatal("resumable result differs from batch result")
	}
}

func TestCollectionArtworkCheckpointRejectsModifiedResult(t *testing.T) {
	matcher, state, img := collectionCheckpointFixture(t)

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			return img, nil
		},
	)

	for !state.Complete {
		if err := AdvanceCollectionArtwork(
			context.Background(),
			state, matcher, loader, nil,
		); err != nil {
			t.Fatal(err)
		}
	}

	state.Result.Status = "verified"

	if err := state.Validate(); err == nil {
		t.Fatal("modified result accepted")
	}
}
