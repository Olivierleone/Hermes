package omnibus

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestAdaptiveParallelResume(t *testing.T) {
	page := benchmarkPage(t)

	pages := [][]byte{
		page, page, page, page,
		[]byte("invalid image"),
		page, page, page, page, page,
	}

	book := &fixtureBook{pages: pages}
	ctx := context.Background()

	expected, err := Scan(ctx, book, ScanResult{}, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, workers := range []int{2, 4, 8} {
		calls := 0

		partial, err := scanParallelResumable(
			ctx, book, ScanResult{},
			func() bool {
				calls++
				return calls > 1
			},
			workers,
		)

		if !errors.Is(err, ErrDeferred) {
			t.Fatalf("workers=%d: expected deferral, got %v", workers, err)
		}

		if partial.NextPage != workers+1 || partial.Complete {
			t.Fatalf("workers=%d: invalid checkpoint", workers)
		}

		resumed, err := scanParallelResumable(
			ctx, book, partial, nil, workers,
		)

		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(expected, resumed) {
			t.Fatalf("workers=%d: resumed results differ", workers)
		}

		t.Logf("workers=%d: resume equivalence PASS", workers)
	}
}
