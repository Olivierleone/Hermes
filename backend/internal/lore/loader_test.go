package lore

import (
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// TestLoreDiscovery verifies supported files are discovered
// and explicit franchise folders are recognized.
func TestLoreDiscovery(t *testing.T) {
	root := t.TempDir()
	marvel := filepath.Join(root, "marvel")

	if err := os.MkdirAll(marvel, 0755); err != nil {
		t.Fatal(err)
	}

	files := []string{
		filepath.Join(marvel, "event.cbl"),
		filepath.Join(root, "chronology.json"),
		filepath.Join(root, "ignored.txt"),
	}

	for _, path := range files {
		if err := os.WriteFile(
			path, []byte("fixture"), 0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	packs, err := Discover(root)

	if err != nil {
		t.Fatal(err)
	}

	if len(packs) != 2 {
		t.Fatalf("Unexpected pack count: %d", len(packs))
	}

	found := false

	for _, pack := range packs {
		if pack.Kind == "cbl" {
			found = pack.UniverseID == "marvel"
		}
	}

	if !found {
		t.Fatal("Franchise association was lost")
	}
}

// TestLoreCBLImport verifies imported reading lists
// are not duplicated during repeated discovery.
func TestLoreCBLImport(t *testing.T) {
	root := t.TempDir()

	db, err := database.Open(
		filepath.Join(root, "hermes.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	if err := EnsureStorage(db); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(root, "example.cbl")

	data := `
<ReadingList>
  <Name>Example event</Name>
  <Books>
    <Book Series="Example" Number="1"/>
  </Books>
</ReadingList>`

	if err := os.WriteFile(
		path, []byte(data), 0600,
	); err != nil {
		t.Fatal(err)
	}

	pack := Pack{
		Path:       path,
		Kind:       "cbl",
		UniverseID: "marvel",
	}

	first, err := Import(db, pack)

	if err != nil {
		t.Fatal(err)
	}

	if first.Imported != 1 || first.Skipped {
		t.Fatalf("Unexpected import: %+v", first)
	}

	second, err := Import(db, pack)

	if err != nil {
		t.Fatal(err)
	}

	if !second.Skipped {
		t.Fatal("Unchanged pack was imported again")
	}

	timelines, err := database.ListReadingTimelines(
		db, 100, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(timelines) != 1 {
		t.Fatal("Duplicate timeline created")
	}
}

// TestLoreChronologyParsing rejects malformed or
// ambiguous JSON chronology documents.
func TestLoreChronologyParsing(t *testing.T) {
	invalid := []string{
		`null`,
		`{"unexpected":true}`,
		`{} {}`,
		`{"source":`,
	}

	for _, value := range invalid {
		if _, err := parseChronology(
			[]byte(value),
		); err == nil {
			t.Fatalf("Invalid chronology accepted: %s", value)
		}
	}
}

// TestLoreChronologyImport verifies fictional dates remain
// separate from publication metadata after importing a pack.
func TestLoreChronologyImport(t *testing.T) {
	root := t.TempDir()

	db, err := database.Open(
		filepath.Join(root, "hermes.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	if err := EnsureStorage(db); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(root, "chronology.json")

	data := `{
        "continuityId": "star-wars-canon",
        "source": {
            "id": "synthetic-lore-test",
            "name": "Synthetic test source",
            "reference": "test-fixture",
            "version": "1",
            "kind": "curated"
        },
        "items": [
            {
                "key": "example-1",
                "title": "Example comic",
                "comic": {
                    "series": "Example",
                    "number": "1",
                    "numberKind": "issue",
                    "publicationYear": 2020
                },
                "fictionalStartYear": -19,
                "dateLabel": "19 BBY",
                "precision": "exact",
                "confidence": "supported"
            }
        ]
    }`

	if err := os.WriteFile(
		path, []byte(data), 0600,
	); err != nil {
		t.Fatal(err)
	}

	result, err := Import(db, Pack{
		Path: path,
		Kind: "chronology",
	})

	if err != nil {
		t.Fatal(err)
	}

	if result.Imported != 1 {
		t.Fatalf("Unexpected result: %+v", result)
	}

	var fictional, published int

	err = db.QueryRow(`
SELECT fictional_start_year, publication_year
FROM chronology_placements
`).Scan(&fictional, &published)

	if err != nil {
		t.Fatal(err)
	}

	if fictional != -19 || published != 2020 {
		t.Fatal("Fictional date was not preserved")
	}
}
