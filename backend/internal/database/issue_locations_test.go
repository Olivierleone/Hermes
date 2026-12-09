package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// issueLocationFixture creates isolated storage for testing
// location persistence without accessing the personal library.
func issueLocationFixture(
	t *testing.T,
) (*sql.DB, CollectedLocationSnapshot) {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		filepath.Join(t.TempDir(), "locations.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
PRAGMA foreign_keys = ON;

CREATE TABLE libraries (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL
);

CREATE TABLE books (
    id TEXT PRIMARY KEY,
    library_id TEXT NOT NULL,
    available INTEGER NOT NULL,
    modified INTEGER NOT NULL,
    size INTEGER NOT NULL,
    format TEXT NOT NULL,
    page_count INTEGER NOT NULL
);

CREATE TABLE catalog_matching_state (
    id INTEGER PRIMARY KEY,
    dirty INTEGER NOT NULL
);

CREATE TABLE chronology_matching_state (
    id INTEGER PRIMARY KEY,
    dirty INTEGER NOT NULL
);

INSERT INTO libraries VALUES ('comics', 'comics');
INSERT INTO books VALUES (
    'omnibus', 'comics', 1, 100, 5000, 'cbz', 200
);
`)

	if err != nil {
		t.Fatal(err)
	}

	if err := migrateCollectedEditions(db); err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
INSERT INTO collected_editions (
    book_id, source, reference,
    source_modified, source_size
)
VALUES ('omnibus', 'fixture', 'fixture', 100, 5000);

INSERT INTO collected_edition_issues (
    book_id, position, match_key, reference_json
)
VALUES
    ('omnibus', 1, 'issue-1', '{"number":"1"}'),
    ('omnibus', 2, 'issue-2', '{"number":"2"}');
`)

	if err != nil {
		t.Fatal(err)
	}

	return db, CollectedLocationSnapshot{
		BookID:         "omnibus",
		SourceModified: 100,
		SourceSize:     5000,
		References: []string{
			`{"number":"1"}`,
			`{"number":"2"}`,
		},
	}
}

// fixtureIssueLocation constructs deterministic test evidence.
func fixtureIssueLocation() CollectedIssueLocation {
	cover := 8

	return CollectedIssueLocation{
		Position:  1,
		PageStart: 8,
		CoverPage: &cover,
		Evidence:  "explicit_issue_folder",
	}
}

func TestIssueLocationPersistence(t *testing.T) {
	db, snapshot := issueLocationFixture(t)
	ctx := context.Background()

	err := SaveCollectedIssueLocations(
		ctx, db, snapshot,
		[]CollectedIssueLocation{fixtureIssueLocation()},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := GetCollectedIssueLocations(
		ctx, db, snapshot.BookID,
	)

	if err != nil || len(result) != 1 ||
		result[0].PageStart != 8 ||
		result[0].CoverPage == nil ||
		*result[0].CoverPage != 8 {
		t.Fatalf("unexpected locations: %+v, %v", result, err)
	}
}

func TestIssueLocationEmptyScanRecorded(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	err := SaveCollectedIssueLocations(
		context.Background(), db, snapshot, nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*)
FROM collected_location_scans
WHERE book_id = 'omnibus'
  AND detector_version = 1
`).Scan(&count)

	if err != nil || count != 1 {
		t.Fatalf("scan not recorded: %d, %v", count, err)
	}
}

func TestIssueLocationRejectsStaleSource(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	snapshot.SourceModified++

	err := SaveCollectedIssueLocations(
		context.Background(), db, snapshot,
		[]CollectedIssueLocation{fixtureIssueLocation()},
	)

	if err == nil {
		t.Fatal("stale archive accepted")
	}
}

func TestIssueLocationRejectsChangedContents(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	snapshot.References[0] = `{"number":"99"}`

	err := SaveCollectedIssueLocations(
		context.Background(), db, snapshot,
		[]CollectedIssueLocation{fixtureIssueLocation()},
	)

	if err == nil {
		t.Fatal("changed collection accepted")
	}
}

func TestIssueLocationRejectsOutOfRangePage(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	location := fixtureIssueLocation()
	location.PageStart = 201
	location.CoverPage = nil

	err := SaveCollectedIssueLocations(
		context.Background(), db, snapshot,
		[]CollectedIssueLocation{location},
	)

	if err == nil {
		t.Fatal("out-of-range page accepted")
	}
}

func TestIssueLocationProtectsLegacyPage(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	_, err := db.Exec(`
UPDATE collected_edition_issues
SET page_start = 25
WHERE book_id = 'omnibus' AND position = 1
`)

	if err != nil {
		t.Fatal(err)
	}

	err = SaveCollectedIssueLocations(
		context.Background(), db, snapshot,
		[]CollectedIssueLocation{fixtureIssueLocation()},
	)

	if err == nil {
		t.Fatal("existing verified location overwritten")
	}
}

func TestIssueLocationRejectsSharedStart(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	first := fixtureIssueLocation()
	second := first
	second.Position = 2

	err := SaveCollectedIssueLocations(
		context.Background(), db, snapshot,
		[]CollectedIssueLocation{first, second},
	)

	if err == nil {
		t.Fatal("shared issue start accepted")
	}
}

func TestIssueLocationHidesStaleResults(t *testing.T) {
	db, snapshot := issueLocationFixture(t)
	ctx := context.Background()

	err := SaveCollectedIssueLocations(
		ctx, db, snapshot,
		[]CollectedIssueLocation{fixtureIssueLocation()},
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
UPDATE books SET modified = 101
WHERE id = 'omnibus'
`)

	if err != nil {
		t.Fatal(err)
	}

	result, err := GetCollectedIssueLocations(
		ctx, db, snapshot.BookID,
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("stale results visible: %+v, %v", result, err)
	}
}

func TestIssueLocationManualEvidenceProtected(t *testing.T) {
	db, snapshot := issueLocationFixture(t)
	ctx := context.Background()

	_, err := db.Exec(`
INSERT INTO collected_issue_locations (
    book_id, position, page_start, cover_page,
    evidence, source_modified, source_size
)
VALUES ('omnibus', 1, 8, 8, 'manual', 100, 5000)
`)

	if err != nil {
		t.Fatal(err)
	}

	err = SaveCollectedIssueLocations(
		ctx, db, snapshot, nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := GetCollectedIssueLocations(
		ctx, db, snapshot.BookID,
	)

	if err != nil || len(result) != 1 ||
		result[0].Evidence != "manual" {
		t.Fatalf("manual evidence lost: %+v, %v", result, err)
	}
}

func TestIssueLocationInvalidatesChangedReference(t *testing.T) {
	db, snapshot := issueLocationFixture(t)
	ctx := context.Background()

	err := SaveCollectedIssueLocations(
		ctx, db, snapshot,
		[]CollectedIssueLocation{fixtureIssueLocation()},
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
UPDATE collected_edition_issues
SET reference_json = '{"number":"99"}'
WHERE book_id = 'omnibus' AND position = 1
`)

	if err != nil {
		t.Fatal(err)
	}

	result, err := GetCollectedIssueLocations(
		ctx, db, snapshot.BookID,
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("old evidence retained: %+v, %v", result, err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM collected_location_scans
`).Scan(&count)

	if err != nil || count != 0 {
		t.Fatalf("old scan retained: %d, %v", count, err)
	}
}
