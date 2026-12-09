package metadataqueue

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// catalogWorkerFixture creates isolated classification
// discovery storage without accessing the personal library.
func catalogWorkerFixture(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		filepath.Join(t.TempDir(), "catalog-worker.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
CREATE TABLE libraries (
    id TEXT PRIMARY KEY,
    type TEXT
);

CREATE TABLE books (
    id TEXT PRIMARY KEY,
    library_id TEXT,
    modified INTEGER,
    size INTEGER,
    available INTEGER,
    format TEXT
);

CREATE TABLE book_metadata (
    book_id TEXT PRIMARY KEY,
    source_modified INTEGER,
    source_size INTEGER,
    series TEXT,
    number TEXT,
    year INTEGER,
    publisher TEXT
);

CREATE TABLE book_metadata_overrides (
    book_id TEXT PRIMARY KEY,
    series TEXT,
    number TEXT,
    year INTEGER,
    publisher TEXT
);

CREATE TABLE comic_universe_manual_modes (
    book_id TEXT PRIMARY KEY
);

CREATE TABLE comic_universe_memberships (
    book_id TEXT,
    source TEXT,
    source_modified INTEGER,
    source_size INTEGER,
    rule_version INTEGER
);

CREATE TABLE collected_editions (
    book_id TEXT PRIMARY KEY,
    source_modified INTEGER,
    source_size INTEGER
);

CREATE TABLE comic_catalog_classification_attempts (
    book_id TEXT PRIMARY KEY,
    source_modified INTEGER,
    source_size INTEGER,
    series TEXT,
    number TEXT,
    publication_year INTEGER,
    original_publisher TEXT,
    catalog_snapshot TEXT,
    rule_version INTEGER,
    status TEXT,
    checked_at INTEGER DEFAULT (unixepoch())
);

INSERT INTO libraries VALUES ('comics', 'comics');

INSERT INTO books VALUES (
    'book-1', 'comics', 100, 5000, 1, 'cbz'
);

INSERT INTO book_metadata VALUES (
    'book-1', 100, 5000, 'The X-Men', '141', 1981, ''
);
`)

	if err != nil {
		t.Fatal(err)
	}

	return db
}

// requireCatalogCandidate retrieves the expected fixture
// and fails the current test if discovery is unsuccessful.
func requireCatalogCandidate(
	t *testing.T,
	db *sql.DB,
	snapshot string,
) database.CatalogClassification {
	t.Helper()

	result, err := nextCatalogClassification(
		context.Background(), db, snapshot, "",
	)

	if err != nil {
		t.Fatal(err)
	}

	return result
}

func TestCatalogWorkerDiscovery(t *testing.T) {
	db := catalogWorkerFixture(t)

	result := requireCatalogCandidate(
		t, db, "fixture-v1",
	)

	if result.BookID != "book-1" ||
		result.Series != "The X-Men" ||
		result.Number != "141" ||
		result.PublicationYear != 1981 ||
		result.CatalogSnapshot != "fixture-v1" {
		t.Fatalf("unexpected candidate: %+v", result)
	}
}

func TestCatalogWorkerAttemptsAreRemembered(t *testing.T) {
	db := catalogWorkerFixture(t)
	ctx := context.Background()

	input := requireCatalogCandidate(
		t, db, "fixture-v1",
	)

	if err := recordCatalogClassificationAttempt(
		ctx, db, input, "missing",
	); err != nil {
		t.Fatal(err)
	}

	_, err := nextCatalogClassification(
		ctx, db, "fixture-v1", "",
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("previous lookup repeated: %v", err)
	}
}

func TestCatalogWorkerSnapshotChangeRetries(t *testing.T) {
	db := catalogWorkerFixture(t)

	input := requireCatalogCandidate(
		t, db, "fixture-v1",
	)

	if err := recordCatalogClassificationAttempt(
		context.Background(), db, input, "missing",
	); err != nil {
		t.Fatal(err)
	}

	requireCatalogCandidate(t, db, "fixture-v2")
}

func TestCatalogWorkerMetadataChangeRetries(t *testing.T) {
	db := catalogWorkerFixture(t)

	input := requireCatalogCandidate(
		t, db, "fixture-v1",
	)

	if err := recordCatalogClassificationAttempt(
		context.Background(), db, input, "missing",
	); err != nil {
		t.Fatal(err)
	}

	_, err := db.Exec(`
UPDATE book_metadata SET number = '142'
`)

	if err != nil {
		t.Fatal(err)
	}

	result := requireCatalogCandidate(
		t, db, "fixture-v1",
	)

	if result.Number != "142" {
		t.Fatalf("changed metadata ignored: %+v", result)
	}
}

func TestCatalogWorkerProtectedBooksExcluded(t *testing.T) {
	cases := []struct {
		name  string
		query string
	}{
		{
			"manual",
			`INSERT INTO comic_universe_manual_modes VALUES ('book-1')`,
		},
		{
			"manga",
			`UPDATE libraries SET type = 'manga'`,
		},
		{
			"unavailable",
			`UPDATE books SET available = 0`,
		},
		{
			"stale metadata",
			`UPDATE books SET modified = 101`,
		},
		{
			"missing year",
			`UPDATE book_metadata SET year = NULL`,
		},
		{
			"existing collection",
			`INSERT INTO collected_editions VALUES ('book-1', 100, 5000)`,
		},
		{
			"omnibus",
			`UPDATE book_metadata SET series = 'X-Men Omnibus'`,
		},
		{
			"publisher already present",
			`UPDATE book_metadata SET publisher = 'Marvel'`,
		},
		{
			"manual membership",
			`INSERT INTO comic_universe_memberships
             VALUES ('book-1', 'manual', NULL, NULL, NULL)`,
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			db := catalogWorkerFixture(t)

			if _, err := db.Exec(item.query); err != nil {
				t.Fatal(err)
			}

			_, err := nextCatalogClassification(
				context.Background(),
				db,
				"fixture-v1",
				"",
			)

			if !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("protected book selected: %v", err)
			}
		})
	}
}

func TestCatalogWorkerCurrentMembershipExcluded(t *testing.T) {
	db := catalogWorkerFixture(t)

	_, err := db.Exec(`
INSERT INTO comic_universe_memberships
VALUES ('book-1', 'automatic', 100, 5000, ?)
`, database.UniverseRuleVersion)

	if err != nil {
		t.Fatal(err)
	}

	_, err = nextCatalogClassification(
		context.Background(), db, "fixture-v1", "",
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("classified book selected: %v", err)
	}
}
