package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func realityOwnershipIntegrationFixture(
	t *testing.T,
) (*sql.DB, ComicReference) {
	t.Helper()

	db, err := Open(filepath.Join(
		t.TempDir(), "reality-ownership.db",
	))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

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
INSERT INTO users(id,username,password_hash,role)
VALUES
    ('atlas-a','atlas-alpha','fixture','reader'),
    ('atlas-b','atlas-beta','fixture','reader');

INSERT INTO collected_editions (
    book_id, source, reference,
    source_modified, source_size
)
VALUES (
    'startup-fixture', 'fixture', 'fixture',
    100, 5000
);

INSERT INTO collected_edition_issues (
    book_id, position, match_key, reference_json
)
VALUES (
    'startup-fixture', 1, 'fixture-issue', ?
);

INSERT INTO user_reading_progress (
    user_id, book_id, current_page, completed
)
VALUES
    ('atlas-a','startup-fixture',200,1),
    ('atlas-b','startup-fixture',17,0);
`, string(encoded))

	if err != nil {
		t.Fatal(err)
	}

	return db, reference
}

func loadIntegrationRealitySnapshot(
	t *testing.T,
	db *sql.DB,
	userID string,
) *RealityOwnershipSnapshot {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	snapshot, err := LoadRealityOwnershipSnapshot(
		ctx, db, userID,
	)

	if err != nil {
		t.Fatal(err)
	}

	return snapshot
}

func TestRealityOwnershipIntegrationAccountIsolation(
	t *testing.T,
) {
	db, reference := realityOwnershipIntegrationFixture(t)

	first := loadIntegrationRealitySnapshot(t, db, "atlas-a")
	second := loadIntegrationRealitySnapshot(t, db, "atlas-b")

	a := first.books["startup-fixture"]
	b := second.books["startup-fixture"]

	if !a.completed || a.currentPage != 200 {
		t.Fatalf("incorrect first account progress: %+v", a)
	}

	if b.completed || b.currentPage != 17 {
		t.Fatalf("incorrect second account progress: %+v", b)
	}

	for _, snapshot := range []*RealityOwnershipSnapshot{
		first, second,
	} {
		result := snapshot.Match(reference)

		if result.Status != "matched" ||
			result.BookID != "startup-fixture" ||
			!result.CollectedEdition ||
			result.Completed ||
			result.CurrentPage != 0 ||
			result.CoverModified != 100 ||
			result.CoverSize != 5000 {
			t.Fatalf("incorrect collected ownership: %+v", result)
		}
	}
}

func TestRealityOwnershipIntegrationSnapshotConsistency(
	t *testing.T,
) {
	db, reference := realityOwnershipIntegrationFixture(t)

	before := loadIntegrationRealitySnapshot(t, db, "atlas-b")

	_, err := db.Exec(`
UPDATE user_reading_progress
SET current_page = 200, completed = 1
WHERE user_id = 'atlas-b'
  AND book_id = 'startup-fixture'
`)

	if err != nil {
		t.Fatal(err)
	}

	after := loadIntegrationRealitySnapshot(t, db, "atlas-b")

	oldState := before.books["startup-fixture"]
	newState := after.books["startup-fixture"]

	if oldState.completed || oldState.currentPage != 17 {
		t.Fatalf("existing snapshot changed: %+v", oldState)
	}

	if !newState.completed || newState.currentPage != 200 {
		t.Fatalf("fresh snapshot did not update: %+v", newState)
	}

	if after.Match(reference).Completed {
		t.Fatal("archive completion leaked into issue progress")
	}
}

func TestRealityOwnershipIntegrationUnavailableArchive(
	t *testing.T,
) {
	db, reference := realityOwnershipIntegrationFixture(t)

	before := loadIntegrationRealitySnapshot(t, db, "atlas-a")

	_, err := db.Exec(`
UPDATE books
SET available = 0
WHERE id = 'startup-fixture'
`)
	if err != nil {
		t.Fatal(err)
	}

	after := loadIntegrationRealitySnapshot(t, db, "atlas-a")

	if before.Match(reference).Status != "matched" {
		t.Fatal("original snapshot lost ownership")
	}

	if after.Match(reference).Status != "missing" {
		t.Fatal("unavailable archive accepted")
	}

	if _, exists := after.books["startup-fixture"]; exists {
		t.Fatal("unavailable archive retained in snapshot")
	}
}

func TestRealityOwnershipIntegrationStaleFingerprint(
	t *testing.T,
) {
	for _, column := range []string{"modified", "size"} {
		t.Run(column, func(t *testing.T) {
			db, reference := realityOwnershipIntegrationFixture(t)

			_, err := db.Exec(
				"UPDATE books SET " + column +
					" = " + column + " + 1 " +
					"WHERE id = 'startup-fixture'",
			)

			if err != nil {
				t.Fatal(err)
			}

			snapshot := loadIntegrationRealitySnapshot(
				t, db, "atlas-a",
			)

			if snapshot.Match(reference).Status != "missing" {
				t.Fatal("stale collected identity accepted")
			}
		})
	}
}

func TestRealityOwnershipIntegrationConnectionRelease(
	t *testing.T,
) {
	db, reference := realityOwnershipIntegrationFixture(t)

	snapshot := loadIntegrationRealitySnapshot(t, db, "atlas-a")

	if db.Stats().InUse != 0 {
		t.Fatal("snapshot retained a database connection")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 2*time.Second,
	)
	defer cancel()

	var count int

	if err := db.QueryRowContext(
		ctx, "SELECT COUNT(*) FROM books",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("unexpected fixture book count: %d", count)
	}

	// Matching must remain possible without an open database.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	results, err := snapshot.MatchBatch(
		ctx, []ComicReference{reference, reference},
	)

	if err != nil || len(results) != 2 {
		t.Fatalf("offline matching failed: %+v %v", results, err)
	}

	for _, result := range results {
		if result.Status != "matched" ||
			result.BookID != "startup-fixture" {
			t.Fatalf("unexpected offline match: %+v", result)
		}
	}
}
