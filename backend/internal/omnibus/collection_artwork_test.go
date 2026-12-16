package omnibus

import (
	"context"
	"image"
	"testing"
)

func TestCollectionArtworkTargetDistance(t *testing.T) {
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

	distance, err := matcher.TargetDistance(
		1, []string{"000000000000000f"},
	)
	if err != nil || distance != 4 {
		t.Fatalf("distance=%d err=%v", distance, err)
	}

	if _, err := matcher.TargetDistance(
		99, []string{"0000000000000000"},
	); err == nil {
		t.Fatal("unknown target accepted")
	}
}

func TestCollectionArtworkReviewOnly(t *testing.T) {
	result := rankCollectionArtworkEvidence(
		CollectionArtworkResult{
			MetronID: 5,
			Evidence: []CollectionArtworkPage{
				{Page: 702, TargetDistance: 26},
				{Page: 706, TargetDistance: 26},
				{Page: 703, TargetDistance: 12},
			},
		},
	)

	if result.Page != 703 ||
		result.WindowGap != 14 ||
		result.Status != "review_required" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCollectionArtworkRejectsTie(t *testing.T) {
	result := rankCollectionArtworkEvidence(
		CollectionArtworkResult{
			MetronID: 5,
			Evidence: []CollectionArtworkPage{
				{Page: 72, TargetDistance: 12},
				{Page: 73, TargetDistance: 12},
			},
		},
	)

	if result.Page != 0 ||
		result.Status != "unresolved" {
		t.Fatalf("tie resolved incorrectly: %+v", result)
	}
}

func TestCollectionArtworkRejectsWeakEvidence(t *testing.T) {
	result := rankCollectionArtworkEvidence(
		CollectionArtworkResult{
			MetronID: 5,
			Evidence: []CollectionArtworkPage{
				{Page: 72, TargetDistance: 24},
				{Page: 73, TargetDistance: 34},
			},
		},
	)

	if result.Page != 0 ||
		result.Status != "unresolved" {
		t.Fatalf("weak evidence accepted: %+v", result)
	}
}

func TestCollectionArtworkRejectsConflict(t *testing.T) {
	result := rankCollectionArtworkEvidence(
		CollectionArtworkResult{
			MetronID: 5,
			Evidence: []CollectionArtworkPage{
				{
					Page:           72,
					TargetDistance: 12,
					GlobalMatch: ArtworkObservation{
						MetronID: 9,
						Accepted: true,
					},
				},
				{Page: 73, TargetDistance: 26},
			},
		},
	)

	if result.Page != 0 ||
		result.Status != "conflict" {
		t.Fatalf("conflict accepted: %+v", result)
	}
}

func TestCollectionArtworkRejectsSingleObservation(t *testing.T) {
	result := rankCollectionArtworkEvidence(
		CollectionArtworkResult{
			MetronID: 5,
			Evidence: []CollectionArtworkPage{
				{Page: 72, TargetDistance: 0},
			},
		},
	)

	if result.Page != 0 ||
		result.Status != "unresolved" {
		t.Fatal("single observation resolved")
	}
}

func TestCollectionArtworkCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			calls++
			return nil, nil
		},
	)

	_, err := RankCollectionArtworkWindow(
		ctx,
		&ArtworkMatcher{},
		loader,
		5,
		NumberedGap{
			FirstPage:     1,
			LastPage:      100,
			PredictedPage: 50,
		},
	)

	if err == nil || calls != 0 {
		t.Fatal("cancelled recovery performed work")
	}
}
