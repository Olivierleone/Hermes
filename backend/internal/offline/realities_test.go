package offline

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// openRealityTestSnapshot opens an optional real metadata
// snapshot for offline integration testing.
func openRealityTestSnapshot(
	t *testing.T,
	env string,
) *Provider {
	t.Helper()

	path := os.Getenv(env)

	if path == "" {
		t.Skip("Integration snapshot not configured")
	}

	provider, err := Open(filepath.Clean(path))

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		provider.Close()
	})

	return provider
}

// TestRealityCatalogV2 validates real catalog coverage,
// pagination, identity isolation and lookup performance.
func TestRealityCatalogV2(t *testing.T) {
	provider := openRealityTestSnapshot(
		t, "HERMES_TEST_METADATA_V2",
	)

	ctx := context.Background()

	available, err := provider.HasRealityCatalog(ctx)

	if err != nil || !available {
		t.Fatalf("Catalog unavailable: %v", err)
	}

	for _, franchise := range []string{"marvel", "dc"} {
		started := time.Now()

		realities, err := provider.ListRealities(
			ctx, franchise, 48, 0,
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(realities) != 48 {
			t.Fatalf("Unexpected reality count: %d", len(realities))
		}

		for _, reality := range realities {
			if reality.Franchise != franchise {
				t.Fatal("Franchise isolation failed")
			}
		}

		t.Logf(
			"%s: %d realities in %s",
			franchise,
			len(realities),
			time.Since(started),
		)
	}

	fixtures := []struct {
		id    int64
		total int
	}{
		{2, 12559},
		{3, 269},
		{62, 139},
		{1, 4412},
	}

	for _, fixture := range fixtures {
		started := time.Now()

		first, err := provider.ListRealityIssues(
			ctx, fixture.id, 48, 0,
		)

		if err != nil {
			t.Fatal(err)
		}

		elapsed := time.Since(started)

		if first.Total != fixture.total ||
			len(first.Issues) != 48 ||
			first.RealityID != fixture.id {
			t.Fatalf(
				"Unexpected reality coverage: %d, %d",
				fixture.id,
				first.Total,
			)
		}

		second, err := provider.ListRealityIssues(
			ctx, fixture.id, 48, 48,
		)

		if err != nil {
			t.Fatal(err)
		}

		seen := make(map[int64]bool)

		for _, issue := range first.Issues {
			seen[issue.ID] = true
		}

		for _, issue := range second.Issues {
			if seen[issue.ID] {
				t.Fatal("Duplicate issue across pages")
			}
		}

		t.Logf(
			"Reality %d: %d issues | 48 loaded in %s",
			fixture.id,
			first.Total,
			elapsed,
		)
	}
}

// TestRealityCatalogLegacy verifies older metadata
// snapshots remain usable without reality tables.
func TestRealityCatalogLegacy(t *testing.T) {
	provider := openRealityTestSnapshot(
		t, "HERMES_TEST_METADATA_V1",
	)

	ctx := context.Background()

	available, err := provider.HasRealityCatalog(ctx)

	if err != nil || available {
		t.Fatalf("Unexpected legacy support: %v", err)
	}

	_, err = provider.ListRealities(
		ctx, "marvel", 48, 0,
	)

	if !errors.Is(err, ErrRealityCatalogUnavailable) {
		t.Fatalf("Unexpected legacy error: %v", err)
	}
}

// TestRealityCatalogValidation verifies bounded requests,
// missing reality identities and context cancellation.
func TestRealityCatalogValidation(t *testing.T) {
	provider := openRealityTestSnapshot(
		t, "HERMES_TEST_METADATA_V2",
	)

	ctx := context.Background()

	_, err := provider.ListRealities(
		ctx, "invalid", 48, 0,
	)

	if !errors.Is(err, ErrInvalidRealityQuery) {
		t.Fatal("Invalid franchise accepted")
	}

	_, err = provider.ListRealityIssues(
		ctx, 2, 201, 0,
	)

	if !errors.Is(err, ErrInvalidRealityQuery) {
		t.Fatal("Unbounded request accepted")
	}

	_, err = provider.ListRealityIssues(
		ctx, 2, 48, -1,
	)

	if !errors.Is(err, ErrInvalidRealityQuery) {
		t.Fatal("Negative offset accepted")
	}

	_, err = provider.ListRealityIssues(
		ctx, 999999999, 48, 0,
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Unexpected missing reality result: %v", err)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	_, err = provider.ListRealities(
		cancelled, "marvel", 48, 0,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Cancellation ignored: %v", err)
	}
}
