package database

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

// catalogIntegrationDatabase creates a fully migrated
// temporary library containing one unidentified comic.
func catalogIntegrationDatabase(
	t *testing.T,
) (*sql.DB, string, CatalogClassification) {
	t.Helper()

	path := filepath.Join(
		t.TempDir(), "catalog-integration.db",
	)

	db, err := Open(path)

	if err != nil {
		t.Fatal(err)
	}

	startupIntegrationBook(t, db)

	_, err = db.Exec(`
INSERT INTO book_metadata_overrides (
    book_id, series, number, year, publisher
)
VALUES (
    'startup-fixture',
    'The X-Men',
    '141',
    1981,
    ''
);
`)

	if err != nil {
		db.Close()
		t.Fatal(err)
	}

	input := CatalogClassification{
		BookID:           "startup-fixture",
		SourceModified:   100,
		SourceSize:       5000,
		Series:           "The X-Men",
		Number:           "141",
		PublicationYear:  1981,
		CatalogPublisher: "Marvel Comics",
		CatalogEditionID: 100,
		CatalogSnapshot:  "integration-fixture",
	}

	return db, path, input
}

func TestCatalogIntegrationPersistence(t *testing.T) {
	db, path, input := catalogIntegrationDatabase(t)

	defer func() {
		if db != nil {
			db.Close()
		}
	}()

	// A catalog match must not establish ownership
	// without current extracted source metadata.
	err := SaveCatalogClassification(db, input)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf(
			"missing source metadata accepted: %v",
			err,
		)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)

	if err != nil {
		t.Fatal(err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*)
FROM comic_catalog_classifications
`).Scan(&count)

	if err != nil || count != 0 {
		t.Fatal("invalid catalog evidence persisted")
	}

	t.Log("Incomplete source evidence rejected")
	t.Log("Rejected evidence remains absent after restart")
}

func TestCatalogIntegrationCurrentEvidence(t *testing.T) {
	db, _, input := catalogIntegrationDatabase(t)

	defer db.Close()

	// Inspect the actual migrated metadata schema and
	// populate only the required current identity fields.
	_, err := db.Exec(`
INSERT INTO book_metadata (
    book_id,
    source_modified,
    source_size,
    series,
    number,
    year,
    publisher
)
VALUES (?, ?, ?, ?, ?, ?, ?)
`, input.BookID,
		input.SourceModified,
		input.SourceSize,
		input.Series,
		input.Number,
		input.PublicationYear,
		input.OriginalPublisher,
	)

	if err != nil {
		t.Fatalf("metadata fixture setup: %v", err)
	}

	if err := SaveCatalogClassification(
		db, input,
	); err != nil {
		t.Fatal(err)
	}

	var universe, evidence string

	err = db.QueryRow(`
SELECT universe_id, evidence
FROM comic_universe_memberships
WHERE book_id = ?
  AND source = 'automatic'
`, input.BookID).Scan(
		&universe, &evidence,
	)

	if err != nil ||
		universe != "marvel" ||
		evidence != "offline_catalog_identity" {
		t.Fatalf(
			"classification missing: %s %s %v",
			universe, evidence, err,
		)
	}

	var publisher string

	err = db.QueryRow(`
SELECT publisher
FROM book_metadata
WHERE book_id = ?
`, input.BookID).Scan(&publisher)

	if err != nil || publisher != "" {
		t.Fatal("original publisher metadata modified")
	}

	if err := SaveCatalogClassification(
		db, input,
	); err != nil {
		t.Fatal(err)
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*)
FROM comic_catalog_classifications
WHERE book_id = ?
`, input.BookID).Scan(&count)

	if err != nil || count != 1 {
		t.Fatal("duplicate classification evidence")
	}

	_, err = db.Exec(`
UPDATE books
SET modified = modified + 1
WHERE id = ?
`, input.BookID)

	if err != nil {
		t.Fatal(err)
	}

	result, err := catalogUniverseSuggestions(
		db, input.BookID,
	)

	if err != nil || len(result) != 0 {
		t.Fatal("stale catalog evidence accepted")
	}

	err = db.QueryRow(`
SELECT COUNT(*)
FROM comic_catalog_classifications
WHERE book_id = ?
`, input.BookID).Scan(&count)

	if err != nil || count != 0 {
		t.Fatal("stale catalog evidence retained")
	}

	t.Log("Catalog classification persisted")
	t.Log("Automatic Marvel membership verified")
	t.Log("Original metadata preserved")
	t.Log("Repeated classification is idempotent")
	t.Log("Source replacement invalidates evidence")
}

func TestCatalogIntegrationManualProtection(t *testing.T) {
	db, _, input := catalogIntegrationDatabase(t)

	defer db.Close()

	_, err := db.Exec(`
INSERT INTO book_metadata (
    book_id,
    source_modified,
    source_size,
    series,
    number,
    year,
    publisher
)
VALUES (?, ?, ?, ?, ?, ?, ?)
`, input.BookID,
		input.SourceModified,
		input.SourceSize,
		input.Series,
		input.Number,
		input.PublicationYear,
		input.OriginalPublisher,
	)

	if err != nil {
		t.Fatalf("metadata fixture setup: %v", err)
	}

	_, err = db.Exec(`
INSERT INTO comic_universe_manual_modes (book_id)
VALUES (?);

INSERT INTO comic_universe_memberships (
    universe_id, book_id, source, evidence
)
VALUES ('dc', ?, 'manual', 'fixture');
`, input.BookID, input.BookID)

	if err != nil {
		t.Fatal(err)
	}

	err = SaveCatalogClassification(db, input)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf(
			"manual assignment was not protected: %v",
			err,
		)
	}

	var universe string

	err = db.QueryRow(`
SELECT universe_id
FROM comic_universe_memberships
WHERE book_id = ?
  AND source = 'manual'
`, input.BookID).Scan(&universe)

	if err != nil || universe != "dc" {
		t.Fatal("manual membership changed")
	}

	t.Log("Manual universe assignment protected")
}
