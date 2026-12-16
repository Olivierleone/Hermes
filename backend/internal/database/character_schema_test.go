package database

import (
	"path/filepath"
	"testing"
)

func TestCharacterSchemasAvailableWithoutWorker(
	t *testing.T,
) {
	filename := filepath.Join(
		t.TempDir(), "characters.sqlite",
	)

	db, err := Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	tables := []string{
		"characters",
		"character_variants",
		"character_references",
		"character_issue_appearances",
		"character_page_proposals",
		"character_index_completed",
		"character_provider_details",
		"character_discovery_jobs",
	}

	verify := func() {
		for _, table := range tables {
			var count int

			err := db.QueryRow(`
                SELECT COUNT(*)
                FROM sqlite_master
                WHERE type='table'
                  AND name=?
            `, table).Scan(&count)

			if err != nil || count != 1 {
				t.Fatalf(
					"Missing schema %s: %v",
					table, err,
				)
			}
		}
	}

	verify()

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	verify()

	t.Log("All character schemas available without worker startup.")
	t.Log("Repeated database migrations are safe.")
}
