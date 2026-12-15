package omnibus

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"testing"
	"time"
)

func artworkControllerImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 128, 192))

	for y := 0; y < 192; y++ {
		for x := 0; x < 128; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x*3 + y) % 256),
				G: uint8((x + y*2) % 256),
				B: uint8((x*2 + y*3) % 256),
				A: 255,
			})
		}
	}

	return img
}

func TestArtworkControllerResume(t *testing.T) {
	refs := artworkStateFixture()

	state, err := NewArtworkRecognitionState(refs)

	if err != nil {
		t.Fatal(err)
	}

	candidates := []Candidate{
		{Page: 4},
		{Page: 27},
		{Page: 50},
	}

	img := artworkControllerImage()

	var opened []int

	load := func(
		ctx context.Context, page int,
	) (image.Image, error) {
		opened = append(opened, page)
		return img, nil
	}

	busyChecks := 0

	busy := func() bool {
		busyChecks++
		return busyChecks >= 4
	}

	err = ScanArtworkRecognition(
		context.Background(),
		state,
		candidates,
		refs,
		load,
		busy,
		time.Second,
	)

	if !errors.Is(err, ErrDeferred) {
		t.Fatal("Reader activity did not defer processing", err)
	}

	if state.Next != 1 ||
		len(state.Observations) != 1 {
		t.Fatal("Completed observation lost")
	}

	t.Log("Reader activity interrupted artwork processing.")
	t.Log("Committed observations:", state.Next)

	encoded, err := json.Marshal(state)

	if err != nil {
		t.Fatal(err)
	}

	var restored ArtworkRecognitionState

	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}

	err = ScanArtworkRecognition(
		context.Background(),
		&restored,
		candidates,
		refs,
		load,
		nil,
		time.Second,
	)

	if err != nil {
		t.Fatal(err)
	}

	if restored.Status != "complete" ||
		restored.Next != 3 ||
		len(restored.Observations) != 3 {
		t.Fatal("Artwork recognition did not resume correctly")
	}

	if len(opened) != 3 ||
		opened[0] != 4 ||
		opened[1] != 27 ||
		opened[2] != 50 {
		t.Fatal("Completed pages were processed again", opened)
	}

	t.Log("Processed pages:", opened)
	t.Log("No duplicate page processing.")
	t.Log("ARTWORK RESUME VALIDATION PASSED")
}

func TestArtworkControllerCancellation(t *testing.T) {
	refs := artworkStateFixture()

	state, err := NewArtworkRecognitionState(refs)

	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	load := func(
		ctx context.Context, page int,
	) (image.Image, error) {
		cancel()
		return artworkControllerImage(), nil
	}

	err = ScanArtworkRecognition(
		ctx,
		state,
		[]Candidate{{Page: 4}},
		refs,
		load,
		nil,
		time.Second,
	)

	if !errors.Is(err, context.Canceled) ||
		state.Next != 0 ||
		len(state.Observations) != 0 {
		t.Fatal("Canceled candidate incorrectly committed")
	}

	t.Log("Canceled page remains available for retry.")
}

func TestArtworkControllerPartialFailure(t *testing.T) {
	refs := artworkStateFixture()

	state, err := NewArtworkRecognitionState(refs)

	if err != nil {
		t.Fatal(err)
	}

	load := func(
		ctx context.Context, page int,
	) (image.Image, error) {
		if page == 27 {
			return nil, errors.New("synthetic decode failure")
		}

		return artworkControllerImage(), nil
	}

	err = ScanArtworkRecognition(
		context.Background(),
		state,
		[]Candidate{
			{Page: 4},
			{Page: 27},
			{Page: 50},
		},
		refs,
		load,
		nil,
		time.Second,
	)

	if err != nil {
		t.Fatal(err)
	}

	if state.Status != "partial" ||
		state.Next != 3 ||
		len(state.Observations) != 2 ||
		len(state.FailedPages) != 1 ||
		state.FailedPages[0] != 27 {
		t.Fatal("Artwork failures incorrectly recorded")
	}

	t.Log("Valid pages processed despite one decode failure.")
	t.Log("Failed page retained:", state.FailedPages[0])
}

func TestArtworkControllerZeroBudget(t *testing.T) {
	refs := artworkStateFixture()

	state, err := NewArtworkRecognitionState(refs)

	if err != nil {
		t.Fatal(err)
	}

	load := func(
		ctx context.Context, page int,
	) (image.Image, error) {
		t.Fatal("Page opened without processing budget")
		return nil, nil
	}

	err = ScanArtworkRecognition(
		context.Background(),
		state,
		[]Candidate{{Page: 4}},
		refs,
		load,
		nil,
		0,
	)

	if !errors.Is(err, ErrDeferred) ||
		state.Next != 0 {
		t.Fatal("Zero-budget processing was not deferred")
	}

	t.Log("Processing budget enforced.")
}
