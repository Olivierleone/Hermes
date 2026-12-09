package database

import (
	"encoding/json"
	"errors"
	"testing"
)

// catalogFixture constructs synthetic reading positions
// shared between multiple curated lists.
func catalogFixture() (CatalogSource, CatalogReadingList) {
	source := CatalogSource{
		ID:        "test-catalog",
		Name:      "Synthetic catalog",
		Reference: "test-fixture",
		Version:   "1",
	}

	year := 2020

	entry := CBLImportEntry{
		Comic: ComicReference{
			Series:          "Example",
			Number:          "1",
			NumberKind:      "unknown",
			StartYear:       &year,
			PublicationYear: &year,
		},
		ExternalReferences: json.RawMessage(
			`[{"name":"cv","seriesId":"10","issueId":"20"}]`,
		),
		RawVolume: "2020",
		RawYear:   "2020",
	}

	return source, CatalogReadingList{
		Path:          "Marvel/example.cbl",
		Name:          "Example reading list",
		PublisherHint: "Marvel",
		Entries:       []CBLImportEntry{entry, entry},
	}
}

// TestCatalogIndexDeduplication verifies repeated source
// references share identities without losing positions.
func TestCatalogIndexDeduplication(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	source, first := catalogFixture()

	second := first
	second.Path = "Marvel/second.cbl"

	result, err := IndexCatalog(
		db, source,
		func(yield func(CatalogReadingList) error) error {
			if err := yield(first); err != nil {
				return err
			}

			return yield(second)
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Lists != 2 ||
		result.Entries != 4 ||
		result.UniqueComics != 1 {
		t.Fatalf("Unexpected index: %+v", result)
	}
}

// TestCatalogIndexReplacement verifies repeated indexing
// replaces an external snapshot without duplicating lists.
func TestCatalogIndexReplacement(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	source, list := catalogFixture()

	produce := func(
		yield func(CatalogReadingList) error,
	) error {
		return yield(list)
	}

	for i := 0; i < 2; i++ {
		if _, err := IndexCatalog(
			db, source, produce,
		); err != nil {
			t.Fatal(err)
		}
	}

	var lists, entries, comics int

	err = db.QueryRow(`
SELECT
    (SELECT COUNT(*) FROM catalog_reading_lists),
    (SELECT COUNT(*) FROM catalog_reading_entries),
    (SELECT COUNT(*) FROM catalog_comics)
`).Scan(&lists, &entries, &comics)

	if err != nil ||
		lists != 1 ||
		entries != 2 ||
		comics != 1 {
		t.Fatalf(
			"Duplicate snapshot: %d %d %d, %v",
			lists, entries, comics, err,
		)
	}
}

// TestCatalogIndexRollback verifies a failed replacement
// preserves the previously committed catalog.
func TestCatalogIndexRollback(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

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

	source.Version = "2"

	_, err = IndexCatalog(
		db, source,
		func(yield func(CatalogReadingList) error) error {
			if err := yield(list); err != nil {
				return err
			}

			return errors.New("synthetic interrupted import")
		},
	)

	if err == nil {
		t.Fatal("Failed catalog replacement accepted")
	}

	var version string
	var count int

	err = db.QueryRow(`
SELECT version,
    (SELECT COUNT(*) FROM catalog_reading_entries)
FROM catalog_sources
WHERE id = ?
`, source.ID).Scan(&version, &count)

	if err != nil || version != "1" || count != 2 {
		t.Fatal("Previous catalog snapshot was lost")
	}
}

// TestCatalogIdentityConflict verifies differing source
// metadata is not silently merged by external ID alone.
func TestCatalogIdentityConflict(t *testing.T) {
	_, list := catalogFixture()

	first := list.Entries[0]
	second := first

	second.Comic.Number = "2"

	a, _, _, err := catalogIdentity(first)

	if err != nil {
		t.Fatal(err)
	}

	b, _, _, err := catalogIdentity(second)

	if err != nil {
		t.Fatal(err)
	}

	if a == b {
		t.Fatal("Conflicting comic identities were merged")
	}
}

// TestCatalogUnnumbered verifies unnumbered references
// survive catalog indexing without invented issue numbers.
func TestCatalogUnnumbered(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	source, list := catalogFixture()

	list.Entries = list.Entries[:1]
	list.Entries[0].Comic.Number = ""

	_, err = IndexCatalog(
		db, source,
		func(yield func(CatalogReadingList) error) error {
			return yield(list)
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	var number string

	err = db.QueryRow(`
SELECT issue_number FROM catalog_comics
`).Scan(&number)

	if err != nil || number != "" {
		t.Fatal("Unnumbered identity was altered")
	}
}
