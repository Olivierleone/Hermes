package database

import "testing"

// TestChronologyReconcileIdle verifies that unchanged
// catalogues do not repeatedly perform matching work.
func TestChronologyReconcileIdle(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	for i := 0; i < 2; i++ {
		count, err := ReconcileChronologyMatches(db)

		if err != nil {
			t.Fatal(err)
		}

		if count != 0 {
			t.Fatalf("Unexpected reconciliation: %d", count)
		}
	}

	var dirty bool

	err = db.QueryRow(`
SELECT dirty
FROM chronology_matching_state
WHERE id = 1
`).Scan(&dirty)

	if err != nil {
		t.Fatal(err)
	}

	if dirty {
		t.Fatal("Empty catalogue remained dirty")
	}
}

// TestChronologyReconcileMissing verifies imported
// fictional placements receive persistent match results.
func TestChronologyReconcileMissing(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	if _, err := ReconcileChronologyMatches(db); err != nil {
		t.Fatal(err)
	}

	input := chronologyImportFixture()

	if _, err := ImportChronology(db, input); err != nil {
		t.Fatal(err)
	}

	count, err := ReconcileChronologyMatches(db)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("Expected one placement, got %d", count)
	}

	var status string
	var candidates int
	var fictionalYear int

	err = db.QueryRow(`
SELECT
    r.status,
    r.candidate_count,
    p.fictional_start_year
FROM chronology_match_results r
JOIN chronology_placements p
    ON p.id = r.placement_id
`).Scan(
		&status,
		&candidates,
		&fictionalYear,
	)

	if err != nil {
		t.Fatal(err)
	}

	if status != "missing" ||
		candidates != 0 ||
		fictionalYear != -19 {
		t.Fatal("Incorrect match status or modified lore date")
	}

	count, err = ReconcileChronologyMatches(db)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("Unchanged chronology was matched again")
	}
}

// TestChronologyReconcileInvalidation verifies catalogue
// invalidation schedules a new matching pass.
func TestChronologyReconcileInvalidation(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	input := chronologyImportFixture()

	if _, err := ImportChronology(db, input); err != nil {
		t.Fatal(err)
	}

	if _, err := ReconcileChronologyMatches(db); err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
UPDATE chronology_placements
SET issue_number = '2'
`)

	if err != nil {
		t.Fatal(err)
	}

	var dirty bool

	err = db.QueryRow(`
SELECT dirty
FROM chronology_matching_state
WHERE id = 1
`).Scan(&dirty)

	if err != nil {
		t.Fatal(err)
	}

	if !dirty {
		t.Fatal("Reference change did not invalidate matching")
	}

	count, err := ReconcileChronologyMatches(db)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("Expected one refreshed placement, got %d", count)
	}
}
