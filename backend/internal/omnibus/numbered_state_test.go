package omnibus

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestNumberedStateRoundTrip(t *testing.T) {
	state := NewNumberedRecognitionState()
	state.Status = "recovering"
	state.Next = 2

	state.Observations = []NumberedObservation{
		{Page: 177, Number: "8", Confidence: .99, Status: "review_required"},
		{Page: 219, Number: "10", Confidence: .99, Status: "review_required"},
	}

	state.Gaps = []NumberedGap{
		{
			Issue:         9,
			FirstPage:     178,
			LastPage:      218,
			PredictedPage: 198,
		},
	}

	state.NextSearch = 3

	if err := state.Validate(2); err != nil {
		t.Fatal(err)
	}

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
		t.Fatal("Checkpoint changed during serialization")
	}

	t.Logf("Restored candidate cursor: %d", restored.Next)
	t.Logf("Restored gap cursor: %d", restored.NextGap)
	t.Logf("Restored search cursor: %d", restored.NextSearch)
	t.Logf("Checkpoint size: %d bytes", len(encoded))
}

func TestNumberedStateRejectsInvalidCheckpoint(t *testing.T) {
	cases := []struct {
		name   string
		change func(*NumberedRecognitionState)
	}{
		{"wrong version", func(s *NumberedRecognitionState) {
			s.Version = "unknown"
		}},
		{"negative cursor", func(s *NumberedRecognitionState) {
			s.Next = -1
		}},
		{"candidate overflow", func(s *NumberedRecognitionState) {
			s.Next = 100
		}},
		{"search overflow", func(s *NumberedRecognitionState) {
			s.NextSearch = 33
		}},
		{"gap overflow", func(s *NumberedRecognitionState) {
			s.NextGap = 1
		}},
		{"invalid status", func(s *NumberedRecognitionState) {
			s.Status = "unknown"
		}},
		{"missing observation", func(s *NumberedRecognitionState) {
			s.Next = 1
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := NewNumberedRecognitionState()
			tc.change(state)

			if state.Validate(2) == nil {
				t.Fatal("Invalid checkpoint accepted")
			}
		})
	}
}
