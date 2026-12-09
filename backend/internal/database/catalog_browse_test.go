package database

import (
	"database/sql"
	"errors"
	"testing"
)

// catalogBrowseFixture creates one indexed reading order
// for database-level browsing tests.
func catalogBrowseFixture(
	t *testing.T,
) (*sql.DB, int64) {
	t.Helper()

	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	source, list := catalogFixture()

	_, err = IndexCatalog(
		db, source,
		func(yield func(CatalogReadingList) error) error {
			return yield(list)
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	var id int64

	if err := db.QueryRow(`
SELECT id FROM catalog_reading_lists
`).Scan(&id); err != nil {
		t.Fatal(err)
	}

	return db, id
}

// TestCatalogBrowsePending prevents invalidated matches
// from appearing as current ownership or missing counts.
func TestCatalogBrowsePending(t *testing.T) {
	db, id := catalogBrowseFixture(t)

	result, err := GetCuratedOrder(db, id, 48, 0)

	if err != nil {
		t.Fatal(err)
	}

	if !result.MatchingPending ||
		result.Order.NextStatus != "pending" ||
		result.Order.MissingCount != 0 ||
		len(result.Entries) != 2 {
		t.Fatalf("Unexpected pending result: %+v", result)
	}

	for _, entry := range result.Entries {
		if entry.Status != "pending" ||
			entry.BookID != "" {
			t.Fatal("Invalidated match was exposed")
		}
	}
}

// TestCatalogBrowseMissing preserves the earliest
// unresolved reading position instead of skipping it.
func TestCatalogBrowseMissing(t *testing.T) {
	db, id := catalogBrowseFixture(t)

	if _, err := ReconcileCatalogMatches(db); err != nil {
		t.Fatal(err)
	}

	result, err := GetCuratedOrder(db, id, 48, 0)

	if err != nil {
		t.Fatal(err)
	}

	if result.Order.MissingCount != 2 ||
		result.Order.NextPosition != 1 ||
		result.Order.NextStatus != "missing" ||
		result.Order.NextBookID != "" {
		t.Fatalf("Incorrect next position: %+v", result)
	}
}

// TestCatalogBrowsePagination preserves source positions
// independently of the requested page.
func TestCatalogBrowsePagination(t *testing.T) {
	db, id := catalogBrowseFixture(t)

	result, err := GetCuratedOrder(db, id, 1, 1)

	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 2 ||
		len(result.Entries) != 1 ||
		result.Entries[0].Position != 2 {
		t.Fatalf("Invalid pagination: %+v", result)
	}
}

// TestCatalogBrowseUnknownOrder verifies missing identities.
func TestCatalogBrowseUnknownOrder(t *testing.T) {
	db, id := catalogBrowseFixture(t)

	_, err := GetCuratedOrder(db, id+100, 48, 0)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Unexpected error: %v", err)
	}
}

// TestCatalogBrowseNoRelevantOrders verifies unmatched
// external lists are not presented as local recommendations.
func TestCatalogBrowseNoRelevantOrders(t *testing.T) {
	db, _ := catalogBrowseFixture(t)

	if _, err := ReconcileCatalogMatches(db); err != nil {
		t.Fatal(err)
	}

	result, err := ListCuratedOrders(
		db, "marvel", "", 24, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 0 ||
		result.Orders == nil ||
		len(result.Orders) != 0 ||
		result.MatchingPending {
		t.Fatalf("Unexpected recommendations: %+v", result)
	}
}

// TestCatalogBrowseUnknownUniverse verifies universe isolation.
func TestCatalogBrowseUnknownUniverse(t *testing.T) {
	db, _ := catalogBrowseFixture(t)

	_, err := ListCuratedOrders(
		db, "invalid-universe", "", 24, 0,
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Unexpected universe error: %v", err)
	}
}
