package database

import (
	"database/sql"
	"errors"
)

// ErrInvalidChronologyConnection indicates an unsupported
// or insufficiently documented story relationship.
var ErrInvalidChronologyConnection = errors.New(
	"invalid chronology connection",
)

// ChronologyConnection represents a sourced relationship
// between two documented fictional placements.
type ChronologyConnection struct {
	ID              string `json:"id"`
	FromPlacementID string `json:"fromPlacementId"`
	ToPlacementID   string `json:"toPlacementId"`
	Relationship    string `json:"relationship"`
	SourceID        string `json:"sourceId"`
	SourceReference string `json:"sourceReference"`
	Confidence      string `json:"confidence"`
	Notes           string `json:"notes"`
}

// migrateChronologyConnections initializes fictional story
// relationships independently of local comic ownership.
func migrateChronologyConnections(db *sql.DB) error {
	tx, err := db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS chronology_connections (
    id TEXT PRIMARY KEY,

    from_placement_id TEXT NOT NULL,
    to_placement_id TEXT NOT NULL,

    relationship TEXT NOT NULL
        CHECK(relationship IN (
            'continues',
            'prequel',
            'sequel',
            'tie_in',
            'crossover',
            'spin_off',
            'alternate_universe',
            'reading_order'
        )),

    source_id TEXT NOT NULL,
    source_reference TEXT NOT NULL,

    confidence TEXT NOT NULL
        CHECK(confidence IN (
            'verified',
            'supported',
            'uncertain',
            'unverified'
        )),

    notes TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK(from_placement_id != to_placement_id),
    CHECK(length(trim(source_reference)) > 0),

    UNIQUE(
        from_placement_id,
        to_placement_id,
        relationship,
        source_id
    ),

    FOREIGN KEY(from_placement_id)
        REFERENCES chronology_placements(id)
        ON DELETE CASCADE,

    FOREIGN KEY(to_placement_id)
        REFERENCES chronology_placements(id)
        ON DELETE CASCADE,

    FOREIGN KEY(source_id)
        REFERENCES chronology_sources(id)
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_chronology_connections_from
ON chronology_connections(from_placement_id);

CREATE INDEX IF NOT EXISTS idx_chronology_connections_to
ON chronology_connections(to_placement_id);
`)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// validateChronologyConnection validates source attribution
// and the supported relationship vocabulary.
func validateChronologyConnection(
	input ChronologyConnection,
) error {
	if !chronologyTextValid(input.FromPlacementID, 200, true) ||
		!chronologyTextValid(input.ToPlacementID, 200, true) ||
		!chronologyTextValid(input.SourceID, 200, true) ||
		!chronologyTextValid(input.SourceReference, 2000, true) ||
		!chronologyTextValid(input.Notes, 10000, false) ||
		input.FromPlacementID == input.ToPlacementID {
		return ErrInvalidChronologyConnection
	}

	switch input.Relationship {
	case "continues",
		"prequel",
		"sequel",
		"tie_in",
		"crossover",
		"spin_off",
		"alternate_universe",
		"reading_order":
	default:
		return ErrInvalidChronologyConnection
	}

	switch input.Confidence {
	case "verified", "supported", "uncertain", "unverified":
	default:
		return ErrInvalidChronologyConnection
	}

	return nil
}

// saveChronologyConnection stores a sourced relationship
// inside an existing transaction.
//
// Cross-continuity links require an explicit relationship
// type that supports crossing continuity boundaries.
func saveChronologyConnection(
	tx *sql.Tx,
	input ChronologyConnection,
) (string, error) {
	if err := validateChronologyConnection(input); err != nil {
		return "", err
	}

	var fromContinuity string
	var toContinuity string

	err := tx.QueryRow(`
SELECT
    first.continuity_id,
    second.continuity_id
FROM chronology_placements first
CROSS JOIN chronology_placements second
WHERE first.id = ?
  AND second.id = ?
`,
		input.FromPlacementID,
		input.ToPlacementID,
	).Scan(
		&fromContinuity,
		&toContinuity,
	)

	if err != nil {
		return "", err
	}

	if fromContinuity != toContinuity {
		switch input.Relationship {
		case "alternate_universe", "crossover":
		default:
			return "", ErrInvalidChronologyConnection
		}
	}

	// A stable identity makes repeated source imports idempotent.
	key := input.ToPlacementID + "\x00" + input.Relationship

	id := chronologyPlacementID(
		input.FromPlacementID,
		input.SourceID,
		key,
	)

	_, err = tx.Exec(`
INSERT INTO chronology_connections (
    id,
    from_placement_id,
    to_placement_id,
    relationship,
    source_id,
    source_reference,
    confidence,
    notes
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)

ON CONFLICT(
    from_placement_id,
    to_placement_id,
    relationship,
    source_id
) DO UPDATE SET
    source_reference = excluded.source_reference,
    confidence = excluded.confidence,
    notes = excluded.notes
`,
		id,
		input.FromPlacementID,
		input.ToPlacementID,
		input.Relationship,
		input.SourceID,
		input.SourceReference,
		input.Confidence,
		input.Notes,
	)

	if err != nil {
		return "", err
	}

	return id, nil
}

// SaveChronologyConnections atomically stores a bounded
// batch of explicitly documented story relationships.
//
// No relationships are inferred from publication dates,
// fictional dates, issue numbering or publisher identity.
func SaveChronologyConnections(
	db *sql.DB,
	inputs []ChronologyConnection,
) error {
	if len(inputs) == 0 || len(inputs) > 10000 {
		return ErrInvalidChronologyConnection
	}

	for _, input := range inputs {
		if err := validateChronologyConnection(input); err != nil {
			return err
		}
	}

	tx, err := db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	for _, input := range inputs {
		if _, err := saveChronologyConnection(
			tx, input,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}
