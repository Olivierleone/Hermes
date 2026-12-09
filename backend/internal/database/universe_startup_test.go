package database

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
)

// startupIntegrationBook inserts a synthetic available
// comic into a fully migrated temporary library.
//
// No actual archive files are required or accessed.
func startupIntegrationBook(
	t *testing.T,
	db *sql.DB,
) {
	t.Helper()

	_, err := db.Exec(`
INSERT INTO books (
    id,
    title,
    path,
    relative_path,
    format,
    size,
    modified,
    page_count,
    available,
    library_id
)
VALUES (
    'startup-fixture',
    'Example Collection',
    '/fixture/example.cbz',
    'example.cbz',
    'cbz',
    5000,
    100,
    200,
    1,
    'default'
)
`)

	if err != nil {
		t.Fatal(err)
	}
}

func TestUniverseStartupCollectedOnly(t *testing.T) {
	path := filepath.Join(
		t.TempDir(), "startup.db",
	)

	db, err := Open(path)

	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		db.Close()
	}()

	startupIntegrationBook(t, db)

	year := 1963

	reference := ComicReference{
		Series:          "The X-Men",
		Number:          "1",
		NumberKind:      "issue",
		Publisher:       "Marvel Comics",
		StartYear:       &year,
		PublicationYear: &year,
	}

	encoded, err := json.Marshal(reference)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
INSERT INTO collected_editions (
    book_id, source, reference,
    source_modified, source_size
)
VALUES (
    'startup-fixture',
    'fixture',
    'fixture',
    100,
    5000
);

INSERT INTO collected_edition_issues (
    book_id,
    position,
    match_key,
    reference_json
)
VALUES (
    'startup-fixture',
    1,
    'fixture-issue',
    ?
);
`, string(encoded))

	if err != nil {
		t.Fatal(err)
	}

	// Force startup reconciliation to examine the book.
	_, err = db.Exec(`
DELETE FROM comic_universe_state
WHERE book_id = 'startup-fixture'
`)

	if err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)

	if err != nil {
		t.Fatal(err)
	}

	var universe, evidence string

	err = db.QueryRow(`
SELECT universe_id, evidence
FROM comic_universe_memberships
WHERE book_id = 'startup-fixture'
  AND source = 'automatic'
`).Scan(&universe, &evidence)

	if err != nil ||
		universe != "marvel" ||
		evidence != "collected_issue_consensus" {
		t.Fatalf(
			"collection startup classification: %s %s %v",
			universe, evidence, err,
		)
	}
}

func TestUniverseStartupMissingCollectionTables(t *testing.T) {
	path := filepath.Join(
		t.TempDir(), "upgrade.db",
	)

	db, err := Open(path)

	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		db.Close()
	}()

	startupIntegrationBook(t, db)

	// Supply a current metadata correction with an
	// intentionally unidentified franchise.
	_, err = db.Exec(`
INSERT INTO book_metadata_overrides (
    book_id, series, publisher
)
VALUES (
    'startup-fixture',
    'Unidentified Comic',
    ''
);

DELETE FROM comic_universe_state
WHERE book_id = 'startup-fixture';

DROP TABLE collected_issue_locations;
DROP TABLE collected_location_scans;
DROP TABLE collected_edition_issues;
DROP TABLE collected_editions;
`)

	if err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	// Simulate reopening a populated older schema
	// without collected-edition storage.
	db, err = Open(path)

	if err != nil {
		t.Fatalf("schema upgrade failed: %v", err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*)
FROM comic_universe_state
WHERE book_id = 'startup-fixture'
  AND rule_version = ?
`, UniverseRuleVersion).Scan(&count)

	if err != nil || count != 1 {
		t.Fatalf(
			"startup reconciliation missing: %d %v",
			count, err,
		)
	}

	err = db.QueryRow(`
SELECT COUNT(*)
FROM books
WHERE id = 'startup-fixture'
`).Scan(&count)

	if err != nil || count != 1 {
		t.Fatal("existing book lost during migration")
	}
}

func TestUniverseStartupIntegrity(t *testing.T) {
	db, err := Open(
		filepath.Join(t.TempDir(), "integrity.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	var integrity string

	err = db.QueryRow(
		"PRAGMA integrity_check",
	).Scan(&integrity)

	if err != nil || integrity != "ok" {
		t.Fatalf(
			"SQLite integrity: %s %v",
			integrity, err,
		)
	}

	rows, err := db.Query(
		"PRAGMA foreign_key_check",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer rows.Close()

	if rows.Next() {
		t.Fatal("foreign key violation")
	}

	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
