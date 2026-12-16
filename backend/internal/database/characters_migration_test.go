package database

import (
	"path/filepath"
	"testing"
)

func TestCharacterMigration(t *testing.T) {
	filename := filepath.Join(
		t.TempDir(), "characters.sqlite",
	)

	db, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	tables := []string{
		"characters",
		"character_variants",
		"character_references",
		"character_issue_appearances",
		"character_page_proposals",
	}

	for _, table := range tables {
		var count int

		err := db.QueryRow(`
            SELECT COUNT(*)
            FROM sqlite_master
            WHERE type = 'table' AND name = ?
        `, table).Scan(&count)

		if err != nil || count != 1 {
			t.Fatalf("missing table %s: %v", table, err)
		}
	}

	if err := migrateCharacters(db); err != nil {
		t.Fatalf("migration not idempotent: %v", err)
	}

	if _, err := db.Exec(`
        INSERT INTO characters (
            id, provider, external_id, name
        ) VALUES
            (1, 'metron', '145', 'Spider-Man'),
            (2, 'metron', '787', 'Norman Osborn')
    `); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
        INSERT INTO characters (
            provider, external_id, name
        ) VALUES ('metron', '145', 'Duplicate')
    `); err == nil {
		t.Fatal("duplicate provider identity accepted")
	}

	if _, err := db.Exec(`
        INSERT INTO character_variants (
            id, character_id, franchise,
            designation, display_name, provenance
        ) VALUES
            (1, 1, 'marvel', 'earth-616',
             'Spider-Man', 'test'),
            (2, 1, 'marvel', 'earth-1610',
             'Ultimate Spider-Man', 'test')
    `); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
        INSERT INTO character_references (
            character_id, source, source_url
        ) VALUES (
            1, 'metron', 'https://example.invalid/art.jpg'
        )
    `); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
        INSERT INTO character_references (
            character_id, source, source_url
        ) VALUES (
            1, 'metron', 'https://example.invalid/art.jpg'
        )
    `); err == nil {
		t.Fatal("duplicate artwork reference accepted")
	}

	if _, err := db.Exec(`
        INSERT INTO character_references (
            character_id, variant_id, source
        ) VALUES (2, 1, 'test')
    `); err == nil {
		t.Fatal("cross-character variant accepted")
	}

	if _, err := db.Exec(`
        INSERT INTO books (
            id, title, path, relative_path,
            format, size, modified, page_count
        ) VALUES (
            'character-test-book',
            'Test comic',
            'character-test.cbz',
            'character-test.cbz',
            'cbz', 100, 200, 45
        )
    `); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
        INSERT INTO character_issue_appearances (
            character_id, book_id, source,
            external_issue_id,
            source_modified, source_size
        ) VALUES (
            1, 'character-test-book',
            'metron', '73959', 200, 100
        )
    `); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
        INSERT INTO character_page_proposals (
            book_id, character_id,
            page, region_key,
            source_modified, source_size,
            pipeline_version, regions_json,
            similarity, margin
        ) VALUES (
            'character-test-book', 1,
            5, 'region-1', 200, 100,
            'test-v1', '[]', 0.8, 0.2
        )
    `); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
        UPDATE character_page_proposals
        SET status = 'confirmed'
    `); err == nil {
		t.Fatal("automatic confirmation permitted")
	}

	if _, err := db.Exec(`
        DELETE FROM books
        WHERE id = 'character-test-book'
    `); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{
		"character_issue_appearances",
		"character_page_proposals",
	} {
		var count int

		err := db.QueryRow(
			"SELECT COUNT(*) FROM " + table,
		).Scan(&count)

		if err != nil || count != 0 {
			t.Fatalf("cascade failed for %s: %v", table, err)
		}
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	var characters, variants int

	if err := reopened.QueryRow(
		"SELECT COUNT(*) FROM characters",
	).Scan(&characters); err != nil {
		t.Fatal(err)
	}

	if err := reopened.QueryRow(
		"SELECT COUNT(*) FROM character_variants",
	).Scan(&variants); err != nil {
		t.Fatal(err)
	}

	if characters != 2 || variants != 2 {
		t.Fatal("character data lost after reopening")
	}

	t.Log("Migration, deduplication, variant isolation,")
	t.Log("foreign keys, proposal protection and persistence passed.")
}
