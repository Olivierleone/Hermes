package omnibus

import (
	"encoding/json"
	"strings"
	"testing"
)

func collectionArtworkStateFixture() []CollectionArtworkTask {
	return []CollectionArtworkTask{
		{
			MetronID: 1,
			Gap: NumberedGap{
				Issue:         2,
				FirstPage:     10,
				LastPage:      30,
				PredictedPage: 20,
			},
		},
		{
			MetronID: 2,
			Gap: NumberedGap{
				Issue:         4,
				FirstPage:     40,
				LastPage:      60,
				PredictedPage: 50,
			},
		},
	}
}

func TestCollectionArtworkStateRoundTrip(t *testing.T) {
	tasks := collectionArtworkStateFixture()
	fingerprint := strings.Repeat("a", 64)

	state, err := NewCollectionArtworkState(
		fingerprint, tasks,
	)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	var restored CollectionArtworkState

	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}

	if err := restored.Validate(fingerprint, tasks); err != nil {
		t.Fatal(err)
	}
}

func TestCollectionArtworkStateRejectsStaleFingerprint(t *testing.T) {
	tasks := collectionArtworkStateFixture()

	state, err := NewCollectionArtworkState(
		strings.Repeat("a", 64), tasks,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.Validate(
		strings.Repeat("b", 64), tasks,
	); err == nil {
		t.Fatal("stale fingerprint accepted")
	}
}

func TestCollectionArtworkStateRejectsChangedPlan(t *testing.T) {
	tasks := collectionArtworkStateFixture()
	fingerprint := strings.Repeat("a", 64)

	state, err := NewCollectionArtworkState(
		fingerprint, tasks,
	)
	if err != nil {
		t.Fatal(err)
	}

	tasks[0].Gap.PredictedPage++

	if err := state.Validate(fingerprint, tasks); err == nil {
		t.Fatal("modified plan accepted")
	}
}

func TestCollectionArtworkStateRejectsDuplicateTarget(t *testing.T) {
	tasks := collectionArtworkStateFixture()
	tasks[1].MetronID = tasks[0].MetronID

	if _, err := NewCollectionArtworkState(
		strings.Repeat("a", 64), tasks,
	); err == nil {
		t.Fatal("duplicate target accepted")
	}
}

func TestCollectionArtworkStateRejectsSkippedWork(t *testing.T) {
	tasks := collectionArtworkStateFixture()
	fingerprint := strings.Repeat("a", 64)

	state, err := NewCollectionArtworkState(
		fingerprint, tasks,
	)
	if err != nil {
		t.Fatal(err)
	}

	state.Next = 1

	if err := state.Validate(fingerprint, tasks); err == nil {
		t.Fatal("unfinished task skipped")
	}
}

func TestCollectionArtworkFingerprintBinding(t *testing.T) {
	refs := []MetronSeriesReference{
		{
			MetronID:  1,
			CoverHash: "0000000000000000",
		},
		{
			MetronID:  2,
			CoverHash: "ffffffffffffffff",
		},
	}

	catalog := []IssueReference{
		{
			ID:       "metron:1",
			Series:   "Example",
			Number:   "1",
			Position: 1,
		},
		{
			ID:       "metron:2",
			Series:   "Example",
			Number:   "2",
			Position: 2,
		},
	}

	tasks := collectionArtworkStateFixture()

	fingerprint := func(archive string) string {
		t.Helper()

		value, err := CollectionArtworkFingerprint(
			archive, refs, catalog, tasks,
		)

		if err != nil {
			t.Fatal(err)
		}

		return value
	}

	original := fingerprint("archive-a")

	if fingerprint("archive-b") == original {
		t.Fatal("archive change not detected")
	}

	refs[0].CoverHash = "0000000000000001"

	if fingerprint("archive-a") == original {
		t.Fatal("reference change not detected")
	}

	refs[0].CoverHash = "0000000000000000"
	catalog[0].Position = 3

	if fingerprint("archive-a") == original {
		t.Fatal("catalog change not detected")
	}

	catalog[0].Position = 1
	tasks[0].Gap.PredictedPage++

	if fingerprint("archive-a") == original {
		t.Fatal("plan change not detected")
	}
}
