package database

import "testing"

// TestCBLReconcilePreservesEntries verifies reconciliation
// cannot change imported reading order or descriptive fields.
func TestCBLReconcilePreservesEntries(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	imported, err := ImportCBLReadingList(
		db,
		CBLImportInput{
			Name:       "Example",
			UniverseID: "marvel",
			Entries: []CBLImportEntry{
				{Comic: ComicReference{
					Series: "Example A",
					Number: "10",
				}},
				{Comic: ComicReference{
					Series: "Example B",
					Number: "2",
				}},
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	before, err := GetTimelineDetail(
		db, imported.TimelineID,
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := ReconcileChronologyMatches(db); err != nil {
		t.Fatal(err)
	}

	after, err := GetTimelineDetail(
		db, imported.TimelineID,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(after.Entries) != len(before.Entries) {
		t.Fatal("Reconciliation changed entry count")
	}

	for i, entry := range after.Entries {
		previous := before.Entries[i]

		if entry.ID != previous.ID ||
			entry.Position != previous.Position ||
			entry.Title != previous.Title {
			t.Fatal("Reconciliation changed entry identity or order")
		}
	}
}

// TestCBLReconcileManualProtection verifies protected
// imported entries are excluded from automatic matching.
func TestCBLReconcileManualProtection(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	imported, err := ImportCBLReadingList(
		db,
		CBLImportInput{
			Name: "Example",
			Entries: []CBLImportEntry{
				{Comic: ComicReference{
					Series: "Example",
					Number: "1",
				}},
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	detail, err := GetTimelineDetail(
		db, imported.TimelineID,
	)

	if err != nil {
		t.Fatal(err)
	}

	id := detail.Entries[0].ID

	tx, err := db.Begin()

	if err != nil {
		t.Fatal(err)
	}

	defer tx.Rollback()

	if err := protectCBLManualLink(tx, id); err != nil {
		t.Fatal(err)
	}

	_, err = tx.Exec(`
UPDATE cbl_import_entries
SET match_evidence = 'test-protected'
WHERE entry_id = ?
`, id)

	if err != nil {
		t.Fatal(err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	if _, err := ReconcileChronologyMatches(db); err != nil {
		t.Fatal(err)
	}

	var evidence string

	err = db.QueryRow(`
SELECT match_evidence
FROM cbl_import_entries
WHERE entry_id = ?
`, id).Scan(&evidence)

	if err != nil {
		t.Fatal(err)
	}

	if evidence != "test-protected" {
		t.Fatal("Manual link protection was ignored")
	}
}

// TestCBLBookLinkComparison verifies optional link
// comparisons used to identify manual corrections.
func TestCBLBookLinkComparison(t *testing.T) {
	a := "a"
	b := "b"

	if !sameCBLBookLink(nil, nil) ||
		!sameCBLBookLink(&a, &a) ||
		sameCBLBookLink(nil, &a) ||
		sameCBLBookLink(&a, nil) ||
		sameCBLBookLink(&a, &b) {
		t.Fatal("Incorrect optional book comparison")
	}
}
