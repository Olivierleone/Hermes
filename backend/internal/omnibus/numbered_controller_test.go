package omnibus

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNumberedControllerUnavailable(t *testing.T) {
	state, err := ScanNumberedRecognition(
		context.Background(),
		nil, nil, nil, nil, nil, nil,
		time.Second,
	)

	if err != nil {
		t.Fatal(err)
	}

	if state.Status != "unavailable" || state.Next != 0 {
		t.Fatal("Unexpected state", state)
	}

	t.Log("Unavailable OCR handled without opening archive.")
}

func TestNumberedControllerReaderPriority(t *testing.T) {
	state, err := ScanNumberedRecognition(
		context.Background(),
		nil, nil, nil, nil, nil,
		func() bool { return true },
		time.Second,
	)

	if !errors.Is(err, ErrDeferred) {
		t.Fatal("Reader priority not respected", err)
	}

	if state.Next != 0 || state.Status != "pending" {
		t.Fatal("Unexpected checkpoint modification")
	}

	t.Log("Controller deferred before archive access.")
}

func TestNumberedControllerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	state, err := ScanNumberedRecognition(
		ctx,
		nil, nil, nil, nil, nil, nil,
		time.Second,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatal("Cancellation not respected", err)
	}

	if state.Next != 0 {
		t.Fatal("Cursor incorrectly advanced")
	}

	t.Log("Cancellation preserved checkpoint.")
}

func TestNumberedControllerCompletedState(t *testing.T) {
	prior := NewNumberedRecognitionState()
	prior.Status = "complete"

	state, err := ScanNumberedRecognition(
		context.Background(),
		nil, prior, nil, nil, nil, nil,
		time.Second,
	)

	if err != nil || state != prior ||
		state.Status != "complete" {
		t.Fatal("Completed checkpoint was modified")
	}

	t.Log("Completed recognition is not repeated.")
}
