package database

import (
	"errors"
	"testing"
)

// chronologyRelationshipImportFixture constructs a
// synthetic sourced pack without asserting real comic lore.
func chronologyRelationshipImportFixture() ChronologyImportInput {
	firstYear := -22
	secondYear := -19

	return ChronologyImportInput{
		ContinuityID: "star-wars-canon",
		Source: ChronologyImportSource{
			ID:        "relationship-import-fixture",
			Name:      "Synthetic relationship fixture",
			Reference: "test-fixture",
			Version:   "1",
			Kind:      "curated",
		},
		Items: []ChronologyImportItem{
			{
				Key:   "first",
				Title: "First synthetic story",
				Comic: ComicReference{
					Series:     "Synthetic series",
					Number:     "1",
					NumberKind: "issue",
				},
				FictionalStartYear: &firstYear,
				Precision:          "exact",
				Confidence:         "supported",
			},
			{
				Key:   "second",
				Title: "Second synthetic story",
				Comic: ComicReference{
					Series:     "Synthetic series",
					Number:     "2",
					NumberKind: "issue",
				},
				FictionalStartYear: &secondYear,
				Precision:          "exact",
				Confidence:         "supported",
			},
		},
		Relationships: []ChronologyImportRelationship{
			{
				FromKey:      "first",
				ToKey:        "second",
				Relationship: "continues",
				Reference:    "synthetic-reference",
				Confidence:   "supported",
			},
		},
	}
}

// TestChronologyRelationshipImport verifies stable source
// keys resolve to the correct persistent graph nodes.
func TestChronologyRelationshipImport(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	input := chronologyRelationshipImportFixture()

	result, err := ImportChronology(db, input)

	if err != nil {
		t.Fatal(err)
	}

	if result.Imported != 2 ||
		result.Relationships != 1 {
		t.Fatalf("Unexpected import result: %+v", result)
	}

	graph, err := GetContinuityChronology(
		db, input.ContinuityID, 48, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(graph.Nodes) != 2 ||
		len(graph.Connections) != 1 {
		t.Fatalf("Unexpected graph: %+v", graph)
	}

	connection := graph.Connections[0]

	expectedFrom := chronologyPlacementID(
		input.ContinuityID,
		input.Source.ID,
		"first",
	)

	expectedTo := chronologyPlacementID(
		input.ContinuityID,
		input.Source.ID,
		"second",
	)

	if connection.FromPlacementID != expectedFrom ||
		connection.ToPlacementID != expectedTo ||
		connection.SourceReference != "synthetic-reference" {
		t.Fatal("Relationship reference resolution failed")
	}
}

// TestChronologyRelationshipImportIdempotent verifies
// importing the same pack cannot duplicate graph branches.
func TestChronologyRelationshipImportIdempotent(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	input := chronologyRelationshipImportFixture()

	for i := 0; i < 2; i++ {
		if _, err := ImportChronology(
			db, input,
		); err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM chronology_connections
`).Scan(&count)

	if err != nil || count != 1 {
		t.Fatalf("Unexpected connection count: %d, %v", count, err)
	}
}

// TestChronologyRelationshipImportRollback ensures a bad
// endpoint cannot leave partially imported story placements.
func TestChronologyRelationshipImportRollback(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	input := chronologyRelationshipImportFixture()
	input.Relationships[0].ToKey = "nonexistent"

	if _, err := ImportChronology(
		db, input,
	); err == nil {
		t.Fatal("Unresolved relationship accepted")
	}

	for _, query := range []string{
		"SELECT COUNT(*) FROM chronology_placements",
		"SELECT COUNT(*) FROM chronology_connections",
		"SELECT COUNT(*) FROM chronology_sources",
	} {
		var count int

		err := db.QueryRow(query).Scan(&count)

		if err != nil || count != 0 {
			t.Fatalf(
				"Failed import left records: %s, %d, %v",
				query, count, err,
			)
		}
	}
}

// TestChronologyRelationshipImportValidation rejects
// duplicate, unsourced and self-referencing relationships.
func TestChronologyRelationshipImportValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*ChronologyImportInput)
	}{
		{
			name: "Duplicate",
			change: func(input *ChronologyImportInput) {
				input.Relationships = append(
					input.Relationships,
					input.Relationships[0],
				)
			},
		},
		{
			name: "MissingReference",
			change: func(input *ChronologyImportInput) {
				input.Relationships[0].Reference = ""
			},
		},
		{
			name: "SelfLink",
			change: func(input *ChronologyImportInput) {
				input.Relationships[0].ToKey = "first"
			},
		},
		{
			name: "InvalidRelationship",
			change: func(input *ChronologyImportInput) {
				input.Relationships[0].Relationship = "invented"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := chronologyRelationshipImportFixture()

			tc.change(&input)

			err := validateChronologyImport(input)

			if !errors.Is(
				err, ErrInvalidChronologyImport,
			) {
				t.Fatalf("Invalid relationship accepted: %v", err)
			}
		})
	}
}

// TestChronologyRelationshipImportCrossContinuity verifies
// explicit cross-continuity source references are supported.
func TestChronologyRelationshipImportCrossContinuity(t *testing.T) {
	db, err := Open(t.TempDir() + "/hermes.db")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	alternate := chronologyRelationshipImportFixture()

	alternate.ContinuityID = "star-wars-legends"
	alternate.Relationships = nil

	if _, err := ImportChronology(
		db, alternate,
	); err != nil {
		t.Fatal(err)
	}

	input := chronologyRelationshipImportFixture()

	input.Relationships[0].ToContinuityID =
		"star-wars-legends"

	input.Relationships[0].Relationship =
		"alternate_universe"

	if _, err := ImportChronology(
		db, input,
	); err != nil {
		t.Fatal(err)
	}

	var target string

	err = db.QueryRow(`
SELECT p.continuity_id
FROM chronology_connections c
JOIN chronology_placements p
    ON p.id = c.to_placement_id
`).Scan(&target)

	if err != nil || target != "star-wars-legends" {
		t.Fatalf("Incorrect target continuity: %s, %v", target, err)
	}
}
