package omnibus

import (
	"context"
	"errors"
	"image"
	"strings"
	"testing"
	"time"
)

func TestCollectionArtworkControllerBudget(t *testing.T) {
	tasks := collectionArtworkStateFixture()
	fingerprint := strings.Repeat("a", 64)

	state, err := NewCollectionArtworkState(
		fingerprint, tasks,
	)
	if err != nil {
		t.Fatal(err)
	}

	refs := []MetronSeriesReference{
		{MetronID: 1, CoverHash: "0000000000000000"},
		{MetronID: 2, CoverHash: "ffffffffffffffff"},
	}

	calls := 0

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			calls++
			return nil, errors.New("unexpected read")
		},
	)

	err = ScanCollectionArtwork(
		context.Background(),
		state, fingerprint, tasks, refs,
		loader, nil, 0,
	)

	if !errors.Is(err, ErrDeferred) ||
		calls != 0 || state.Next != 0 {
		t.Fatal("zero budget performed work")
	}
}

func TestCollectionArtworkControllerReaderBusy(t *testing.T) {
	tasks := collectionArtworkStateFixture()
	fingerprint := strings.Repeat("a", 64)

	state, err := NewCollectionArtworkState(
		fingerprint, tasks,
	)
	if err != nil {
		t.Fatal(err)
	}

	refs := []MetronSeriesReference{
		{MetronID: 1, CoverHash: "0000000000000000"},
		{MetronID: 2, CoverHash: "ffffffffffffffff"},
	}

	calls := 0

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			calls++
			return nil, errors.New("unexpected read")
		},
	)

	err = ScanCollectionArtwork(
		context.Background(),
		state, fingerprint, tasks, refs,
		loader,
		func() bool { return true },
		time.Second,
	)

	if !errors.Is(err, ErrDeferred) ||
		calls != 0 || state.Next != 0 {
		t.Fatal("busy reader did not defer controller")
	}
}

func TestCollectionArtworkControllerPageBounds(t *testing.T) {
	tasks := collectionArtworkStateFixture()

	if err := ValidateCollectionArtworkPageCount(
		tasks, 100,
	); err != nil {
		t.Fatal(err)
	}

	if err := ValidateCollectionArtworkPageCount(
		tasks, 20,
	); err == nil {
		t.Fatal("out-of-archive recovery accepted")
	}
}

func TestCollectionArtworkControllerDuplicateLocations(t *testing.T) {
	state := &CollectionArtworkState{
		Next: 2,
		Tasks: []CollectionArtworkCheckpoint{
			{
				Complete: true,
				Result: &CollectionArtworkResult{
					MetronID: 1,
					Page:     72,
					Status:   "review_required",
				},
			},
			{
				Complete: true,
				Result: &CollectionArtworkResult{
					MetronID: 2,
					Page:     72,
					Status:   "review_required",
				},
			},
		},
	}

	results := CollectionArtworkReviewResults(state)

	if len(results) != 2 {
		t.Fatal("missing results")
	}

	for _, result := range results {
		if result.Page != 0 ||
			result.Status != "conflict" {
			t.Fatal("duplicate location escaped reconciliation")
		}
	}

	if state.Tasks[0].Result.Page != 72 {
		t.Fatal("original checkpoint was modified")
	}
}

func TestCollectionArtworkControllerReversedLocations(t *testing.T) {
	state := &CollectionArtworkState{
		Next: 2,
		Tasks: []CollectionArtworkCheckpoint{
			{
				Complete: true,
				Result: &CollectionArtworkResult{
					MetronID: 1,
					Page:     90,
					Status:   "review_required",
				},
			},
			{
				Complete: true,
				Result: &CollectionArtworkResult{
					MetronID: 2,
					Page:     80,
					Status:   "review_required",
				},
			},
		},
	}

	results := CollectionArtworkReviewResults(state)

	if len(results) != 2 {
		t.Fatal("missing results")
	}

	for _, result := range results {
		if result.Page != 0 ||
			result.Status != "conflict" {
			t.Fatal("reversed recovery escaped reconciliation")
		}
	}
}

func TestCollectionArtworkControllerIncompleteResults(t *testing.T) {
	state := &CollectionArtworkState{
		Next: 0,
		Tasks: []CollectionArtworkCheckpoint{
			{},
		},
	}

	if results := CollectionArtworkReviewResults(state); len(results) != 0 {
		t.Fatal("incomplete results exposed")
	}
}

func TestCollectionArtworkControllerDynamicPlanning(t *testing.T) {
	year := 2005
	volume := 1
	distance := 4
	margin := 12

	catalog := []IssueReference{
		{
			ID: "local-a", Series: "Alpha",
			Number: "1", Position: 1,
			StartYear: &year, RunVolume: &volume,
		},
		{
			ID: "local-b", Series: "Beta",
			Number: "1", Position: 2,
			StartYear: &year, RunVolume: &volume,
		},
		{
			ID: "local-c", Series: "Gamma",
			Number: "1", Position: 3,
			StartYear: &year, RunVolume: &volume,
		},
	}

	refs := []MetronSeriesReference{
		{
			MetronID: 11, Series: "Alpha",
			Number: "1", StartYear: year,
			RunVolume: volume,
		},
		{
			MetronID: 22, Series: "Beta",
			Number: "1", StartYear: year,
			RunVolume: volume,
		},
		{
			MetronID: 33, Series: "Gamma",
			Number: "1", StartYear: year,
			RunVolume: volume,
		},
	}

	fusion := []ArtworkFusionResult{
		{
			Page:           10,
			MetronID:       11,
			Status:         "artwork_only",
			Distance:       &distance,
			Gap:            &margin,
			ReviewRequired: true,
		},
		{
			Page:           50,
			MetronID:       33,
			Status:         "artwork_only",
			Distance:       &distance,
			Gap:            &margin,
			ReviewRequired: true,
		},
	}

	tasks := PlanCollectionArtworkTasks(
		catalog, refs, fusion,
	)

	if len(tasks) != 1 ||
		tasks[0].MetronID != 22 ||
		tasks[0].Gap.PredictedPage != 30 {
		t.Fatalf("unexpected tasks: %+v", tasks)
	}

	// Ambiguous publication-run mapping must be rejected.
	duplicate := refs[1]
	duplicate.MetronID = 44

	refs = append(refs, duplicate)

	if tasks := PlanCollectionArtworkTasks(
		catalog, refs, fusion,
	); len(tasks) != 0 {
		t.Fatal("ambiguous reference mapping accepted")
	}
}
