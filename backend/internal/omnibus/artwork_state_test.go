package omnibus

import (
	"encoding/json"
	"reflect"
	"testing"
)

func artworkStateFixture() []MetronSeriesReference {
	return []MetronSeriesReference{
		{
			MetronID:  10,
			SeriesID:  1,
			Number:    "1",
			CoverHash: "0000000000000000",
		},
		{
			MetronID:  20,
			SeriesID:  1,
			Number:    "2",
			CoverHash: "ffffffffffffffff",
		},
	}
}

func TestArtworkStateRestart(t *testing.T) {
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

	state.Status = "processing"
	state.Next = 1

	state.Observations = []ArtworkObservation{
		{
			Page:     4,
			MetronID: 10,
			Distance: 2,
			Gap:      20,
			Accepted: true,
		},
	}

	encoded, err := json.Marshal(state)

	if err != nil {
		t.Fatal(err)
	}

	var restored ArtworkRecognitionState

	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(state, &restored) {
		t.Fatal("Artwork checkpoint changed after restoration")
	}

	if err := restored.Validate(
		candidates,
		state.ReferenceFingerprint,
	); err != nil {
		t.Fatal(err)
	}

	if candidates[restored.Next].Page != 27 {
		t.Fatal("Incorrect restored artwork cursor")
	}

	t.Log("Artwork checkpoint restored.")
	t.Log("Next physical page:", candidates[restored.Next].Page)
	t.Log("Checkpoint size:", len(encoded), "bytes")
}

func TestArtworkStateReferenceInvalidation(t *testing.T) {
	refs := artworkStateFixture()

	state, err := NewArtworkRecognitionState(refs)

	if err != nil {
		t.Fatal(err)
	}

	refs[0].CoverHash = "0000000000000001"

	fingerprint, err := ArtworkReferenceFingerprint(refs)

	if err != nil {
		t.Fatal(err)
	}

	if fingerprint == state.ReferenceFingerprint {
		t.Fatal("Reference change not detected")
	}

	if err := state.Validate(
		[]Candidate{{Page: 4}},
		fingerprint,
	); err == nil {
		t.Fatal("Outdated artwork checkpoint accepted")
	}

	t.Log("Changed reference manifest invalidates checkpoint.")
}

func TestArtworkStateStableFingerprint(t *testing.T) {
	refs := artworkStateFixture()

	first, err := ArtworkReferenceFingerprint(refs)

	if err != nil {
		t.Fatal(err)
	}

	refs[0], refs[1] = refs[1], refs[0]

	second, err := ArtworkReferenceFingerprint(refs)

	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Fatal("Reference ordering changed fingerprint")
	}

	t.Log("Reference fingerprint is order independent.")
}

func TestArtworkStateRejectsCorruption(t *testing.T) {
	candidates := []Candidate{
		{Page: 4},
		{Page: 27},
	}

	cases := []struct {
		name   string
		change func(*ArtworkRecognitionState)
	}{
		{
			"invalid cursor",
			func(s *ArtworkRecognitionState) {
				s.Next = 3
			},
		},
		{
			"missing observation",
			func(s *ArtworkRecognitionState) {
				s.Next = 1
				s.Status = "processing"
			},
		},
		{
			"premature completion",
			func(s *ArtworkRecognitionState) {
				s.Status = "complete"
			},
		},
		{
			"wrong version",
			func(s *ArtworkRecognitionState) {
				s.Version = "obsolete"
			},
		},
		{
			"wrong page",
			func(s *ArtworkRecognitionState) {
				s.Status = "processing"
				s.Next = 1
				s.FailedPages = []int{27}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state, err := NewArtworkRecognitionState(
				artworkStateFixture(),
			)

			if err != nil {
				t.Fatal(err)
			}

			tc.change(state)

			if err := state.Validate(
				candidates,
				state.ReferenceFingerprint,
			); err == nil {
				t.Fatal("Corrupt checkpoint accepted")
			}
		})
	}
}

func TestArtworkStateCompletion(t *testing.T) {
	state, err := NewArtworkRecognitionState(
		artworkStateFixture(),
	)

	if err != nil {
		t.Fatal(err)
	}

	candidates := []Candidate{{Page: 4}}

	state.Next = 1
	state.FailedPages = []int{4}
	state.finish(len(candidates))

	if state.Status != "partial" {
		t.Fatal("Failure incorrectly reported as complete")
	}

	if err := state.Validate(
		candidates,
		state.ReferenceFingerprint,
	); err != nil {
		t.Fatal(err)
	}

	t.Log("Failed artwork pages preserved in partial state.")
}
