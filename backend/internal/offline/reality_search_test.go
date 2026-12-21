package offline

import (
	"context"
	"errors"
	"testing"
)

func TestRealitySearchCatalog(t *testing.T) {
	provider := realityMembershipFixture(t)
	ctx := context.Background()

	_, err := provider.db.Exec(`
INSERT INTO reality_catalog VALUES
    (3, 'dc', 'Main reality', 'Earth-616', 1961, 0),
    (4, 'marvel', 'Literal % world', 'Earth-400', NULL, 0),
    (5, 'marvel', 'Literal _ world', 'Earth-500', NULL, 0),
    (6, 'marvel', 'Unrelated world', 'Earth-600', NULL, 0);
`)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		franchise string
		search    string
		aliases   []string
		total     int
		id        int64
	}{
		{"designation", "marvel", "Earth-616", nil, 1, 1},
		{"case insensitive", "marvel", "earth-616", nil, 1, 1},
		{"name", "marvel", "Alternate reality", nil, 1, 2},
		{"franchise isolation", "dc", "Earth-616", nil, 1, 3},
		{"alias", "marvel", "Ultimate fixture", []string{"Earth-811"}, 1, 2},
		{"percent literal", "marvel", "%", nil, 1, 4},
		{"underscore literal", "marvel", "_", nil, 1, 5},
		{"unknown", "marvel", "nonexistent", nil, 0, 0},
		{"injection literal", "marvel", "' OR 1=1 --", nil, 0, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			page, err := provider.SearchRealities(
				ctx, tc.franchise, tc.search,
				tc.aliases, 48, 0,
			)

			if err != nil {
				t.Fatal(err)
			}

			if page.Total != tc.total ||
				len(page.Realities) != tc.total {
				t.Fatalf("unexpected search result: %+v", page)
			}

			if tc.id != 0 && page.Realities[0].ID != tc.id {
				t.Fatalf("incorrect reality: %+v", page.Realities)
			}
		})
	}
}

func TestRealitySearchPagination(t *testing.T) {
	provider := realityMembershipFixture(t)
	ctx := context.Background()

	seen := make(map[int64]bool)

	for offset := 0; offset < 2; offset++ {
		page, err := provider.SearchRealities(
			ctx, "marvel", "", nil, 1, offset,
		)

		if err != nil {
			t.Fatal(err)
		}

		if page.Total != 2 ||
			page.Offset != offset ||
			page.Limit != 1 ||
			len(page.Realities) != 1 {
			t.Fatalf("incorrect pagination: %+v", page)
		}

		id := page.Realities[0].ID

		if seen[id] {
			t.Fatal("duplicate reality across pages")
		}

		seen[id] = true
	}

	page, err := provider.SearchRealities(
		ctx, "marvel", "", nil, 1, 100,
	)

	if err != nil ||
		page.Total != 2 ||
		len(page.Realities) != 0 {
		t.Fatalf("incorrect out-of-range page: %+v %v", page, err)
	}
}

func TestRealitySearchValidation(t *testing.T) {
	provider := realityMembershipFixture(t)
	ctx := context.Background()

	for _, tc := range []struct {
		franchise string
		limit     int
		offset    int
	}{
		{"invalid", 48, 0},
		{"marvel", 0, 0},
		{"marvel", 201, 0},
		{"marvel", 48, -1},
	} {
		_, err := provider.SearchRealities(
			ctx, tc.franchise, "", nil,
			tc.limit, tc.offset,
		)

		if !errors.Is(err, ErrInvalidRealityQuery) {
			t.Fatalf("invalid query accepted: %+v %v", tc, err)
		}
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	_, err := provider.SearchRealities(
		cancelled, "marvel", "", nil, 48, 0,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation ignored: %v", err)
	}

	if _, err := provider.db.Exec(
		"DELETE FROM metadata_info WHERE key = 'reality_catalog_version'",
	); err != nil {
		t.Fatal(err)
	}

	_, err = provider.SearchRealities(
		ctx, "marvel", "", nil, 48, 0,
	)

	if !errors.Is(err, ErrRealityCatalogUnavailable) {
		t.Fatalf("legacy compatibility failed: %v", err)
	}
}
