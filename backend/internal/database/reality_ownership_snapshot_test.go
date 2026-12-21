package database

import (
	"context"
	"errors"
	"testing"
)

func ownershipSnapshotFixture() (
	*RealityOwnershipSnapshot,
	ComicReference,
	ComicMatchCandidate,
) {
	candidate := realityDiscoveryFixture()

	reference := ComicReference{
		Series:          candidate.Series,
		Number:          candidate.Number,
		NumberKind:      "unknown",
		Publisher:       candidate.Publisher,
		StartYear:       candidate.StartYear,
		PublicationYear: candidate.PublicationYear,
	}

	key := chronologyCandidateKey(
		reference.Series, reference.Number,
	)

	contained := candidate
	contained.BookID = "omnibus"

	snapshot := &RealityOwnershipSnapshot{
		standalone: indexChronologyCandidates(
			[]ComicMatchCandidate{candidate},
		),
		collected: collectedMatchIndex{
			key: []ComicMatchCandidate{contained},
		},
		books: map[string]realitySnapshotBook{
			candidate.BookID: {
				modified:    123456789,
				size:        50000,
				completed:   true,
				currentPage: 24,
			},
			"omnibus": {
				modified:    987654321,
				size:        900000,
				completed:   true,
				currentPage: 850,
			},
		},
	}

	return snapshot, reference, candidate
}

func TestRealityOwnershipSnapshotStandalone(t *testing.T) {
	snapshot, reference, candidate := ownershipSnapshotFixture()

	result := snapshot.Match(reference)

	if result.Status != "matched" ||
		result.BookID != candidate.BookID ||
		result.CollectedEdition ||
		!result.Completed ||
		result.CurrentPage != 24 ||
		result.CoverModified != 123456789 ||
		result.CoverSize != 50000 ||
		result.Evidence != "inferred_regular_issue" {
		t.Fatalf("unexpected standalone match: %+v", result)
	}
}

func TestRealityOwnershipSnapshotCollected(t *testing.T) {
	snapshot, reference, _ := ownershipSnapshotFixture()

	snapshot.standalone = nil

	result := snapshot.Match(reference)

	if result.Status != "matched" ||
		result.BookID != "omnibus" ||
		!result.CollectedEdition ||
		result.Evidence != "collected_edition" ||
		result.Completed ||
		result.CurrentPage != 0 ||
		result.CoverModified != 987654321 {
		t.Fatalf("unexpected collected match: %+v", result)
	}
}

func TestRealityOwnershipSnapshotAmbiguous(t *testing.T) {
	snapshot, reference, candidate := ownershipSnapshotFixture()

	duplicate := candidate
	duplicate.BookID = "duplicate"

	snapshot.standalone = indexChronologyCandidates(
		[]ComicMatchCandidate{candidate, duplicate},
	)

	result := snapshot.Match(reference)

	if result.Status != "ambiguous" ||
		result.BookID != "" ||
		result.Completed {
		t.Fatalf("ambiguous match accepted: %+v", result)
	}
}

func TestRealityOwnershipSnapshotMissing(t *testing.T) {
	snapshot, reference, _ := ownershipSnapshotFixture()

	reference.Number = "9999"

	result := snapshot.Match(reference)

	if result.Status != "missing" ||
		result.BookID != "" {
		t.Fatalf("unexpected missing result: %+v", result)
	}
}

func TestRealityOwnershipSnapshotWrongYear(t *testing.T) {
	snapshot, reference, _ := ownershipSnapshotFixture()

	year := 2015
	reference.PublicationYear = &year

	result := snapshot.Match(reference)

	if result.Status != "missing" ||
		result.BookID != "" {
		t.Fatalf("incorrect publication accepted: %+v", result)
	}
}

func TestRealityOwnershipSnapshotUncertain(t *testing.T) {
	snapshot, reference, _ := ownershipSnapshotFixture()

	reference.PublicationYear = nil

	result := snapshot.Match(reference)

	if result.Status != "uncertain" ||
		result.BookID != "" {
		t.Fatalf("insufficient identity accepted: %+v", result)
	}
}

func TestRealityOwnershipSnapshotUnavailable(t *testing.T) {
	snapshot, reference, candidate := ownershipSnapshotFixture()

	delete(snapshot.books, candidate.BookID)

	result := snapshot.Match(reference)

	if result.Status != "missing" ||
		result.BookID != "" {
		t.Fatalf("unavailable archive accepted: %+v", result)
	}
}

func TestRealityOwnershipSnapshotInProgress(t *testing.T) {
	snapshot, reference, candidate := ownershipSnapshotFixture()

	state := snapshot.books[candidate.BookID]
	state.completed = false
	state.currentPage = 12

	snapshot.books[candidate.BookID] = state

	result := snapshot.Match(reference)

	if result.Status != "matched" ||
		result.Completed ||
		result.CurrentPage != 12 {
		t.Fatalf("incorrect reading progress: %+v", result)
	}
}

func TestRealityOwnershipSnapshotUnread(t *testing.T) {
	snapshot, reference, candidate := ownershipSnapshotFixture()

	state := snapshot.books[candidate.BookID]
	state.completed = false
	state.currentPage = 0

	snapshot.books[candidate.BookID] = state

	result := snapshot.Match(reference)

	if result.Status != "matched" ||
		result.Completed ||
		result.CurrentPage != 0 {
		t.Fatalf("incorrect unread state: %+v", result)
	}
}

func TestRealityOwnershipSnapshotBatch(t *testing.T) {
	snapshot, reference, _ := ownershipSnapshotFixture()

	missing := reference
	missing.Number = "9999"

	result, err := snapshot.MatchBatch(
		context.Background(),
		[]ComicReference{reference, missing, reference},
	)

	if err != nil ||
		len(result) != 3 ||
		result[0].Status != "matched" ||
		result[1].Status != "missing" ||
		result[2].Status != "matched" {
		t.Fatalf("unexpected batch: %+v, %v", result, err)
	}
}

func TestRealityOwnershipSnapshotBatchLimit(t *testing.T) {
	snapshot, reference, _ := ownershipSnapshotFixture()

	references := make([]ComicReference, 200)

	for index := range references {
		references[index] = reference
	}

	result, err := snapshot.MatchBatch(
		context.Background(), references,
	)

	if err != nil || len(result) != 200 {
		t.Fatalf("valid batch rejected: %v", err)
	}

	result, err = snapshot.MatchBatch(
		context.Background(),
		append(references, reference),
	)

	if !errors.Is(err, ErrInvalidChronologyImport) ||
		result != nil {
		t.Fatal("oversized batch accepted")
	}
}

func TestRealityOwnershipSnapshotEmptyBatch(t *testing.T) {
	snapshot, _, _ := ownershipSnapshotFixture()

	result, err := snapshot.MatchBatch(
		context.Background(), nil,
	)

	if err != nil || result == nil || len(result) != 0 {
		t.Fatalf("unexpected empty batch: %+v, %v", result, err)
	}
}

func TestRealityOwnershipSnapshotCancellation(t *testing.T) {
	snapshot, reference, _ := ownershipSnapshotFixture()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := snapshot.MatchBatch(
		ctx, []ComicReference{reference},
	)

	if !errors.Is(err, context.Canceled) ||
		result != nil {
		t.Fatal("cancelled batch continued")
	}
}

func TestRealityOwnershipSnapshotRequiresAccount(t *testing.T) {
	result, err := LoadRealityOwnershipSnapshot(
		context.Background(), nil, "",
	)

	if err == nil || result != nil {
		t.Fatal("anonymous snapshot accepted")
	}
}

func TestRealityOwnershipSnapshotCancelledLoad(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := LoadRealityOwnershipSnapshot(
		ctx, nil, "fixture-user",
	)

	if !errors.Is(err, context.Canceled) ||
		result != nil {
		t.Fatal("cancelled snapshot load continued")
	}
}
