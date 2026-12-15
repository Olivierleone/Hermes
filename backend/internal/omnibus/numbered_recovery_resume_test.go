package omnibus

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func recoveryTestState() *NumberedRecognitionState {
	state := NewNumberedRecognitionState()

	state.Status = "recovering"
	state.Next = 2

	state.Observations = []NumberedObservation{
		{
			Page:       585,
			Number:     "27",
			Confidence: .99,
			Status:     "review_required",
		},
		{
			Page:       623,
			Number:     "29",
			Confidence: .99,
			Status:     "review_required",
		},
	}

	state.Gaps = []NumberedGap{
		{
			Issue:         28,
			FirstPage:     586,
			LastPage:      622,
			PredictedPage: 604,
		},
	}

	state.NextSearch = 1

	return state
}

func TestNumberedRecoveryReaderPriority(t *testing.T) {
	state := recoveryTestState()

	before, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	err = AdvanceNumberedRecovery(
		context.Background(),
		nil,
		nil,
		state,
		func() bool { return true },
	)

	if !errors.Is(err, ErrDeferred) {
		t.Fatal("Recovery did not defer for reader", err)
	}

	after, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	if string(before) != string(after) {
		t.Fatal("Checkpoint changed during reader interruption")
	}

	t.Log("Reader priority preserved.")
	t.Log("Search cursor unchanged.")
}

func TestNumberedRecoveryCancellation(t *testing.T) {
	state := recoveryTestState()

	before, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = AdvanceNumberedRecovery(
		ctx, nil, nil, state, nil,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatal("Cancellation not respected", err)
	}

	after, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	if string(before) != string(after) {
		t.Fatal("Checkpoint changed after cancellation")
	}

	t.Log("Cancellation respected.")
	t.Log("No checkpoint progress lost.")
}

func TestNumberedRecoveryRestartCursor(t *testing.T) {
	state := recoveryTestState()

	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	var restored NumberedRecognitionState

	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}

	if err := restored.Validate(2); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(state, &restored) {
		t.Fatal("Checkpoint changed after restart")
	}

	pages := NumberedGapSearchOrder(
		restored.Gaps[restored.NextGap],
		NumberedRecoverySearchLimit,
	)

	nextPage := pages[restored.NextSearch]

	if nextPage != 603 {
		t.Fatal("Incorrect resumed page", nextPage)
	}

	t.Log("Previously searched page: 604")
	t.Logf("Next page after restart: %d", nextPage)
	t.Logf("Serialized checkpoint: %d bytes", len(encoded))
}

func TestNumberedRecoveryCompletion(t *testing.T) {
	state := recoveryTestState()

	state.Recoveries = []NumberedRecovery{
		{
			Issue:      28,
			Page:       603,
			Confidence: .998,
			Checked:    2,
			Status:     "review_required",
		},
	}

	state.NextGap = 1
	state.NextSearch = 0

	err := AdvanceNumberedRecovery(
		context.Background(),
		nil, nil, state, nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	if state.Status != "complete" {
		t.Fatal("Recovery did not complete", state.Status)
	}

	t.Log("Completed recovery retained.")
	t.Log("Identity remains review_required.")
}
