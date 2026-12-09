package database

import (
	"database/sql"
	"fmt"
	"strings"
	"unicode/utf8"
)

// TimelineConnection represents an explicit relationship
// between two entries in a reading universe.
type TimelineConnection struct {
	ID              string `json:"id"`
	TimelineID      string `json:"timelineId"`
	FromEntryID     string `json:"fromEntryId"`
	ToEntryID       string `json:"toEntryId"`
	Relationship    string `json:"relationship"`
	Provenance      string `json:"provenance"`
	SourceReference string `json:"sourceReference"`
	Confirmed       bool   `json:"confirmed"`
	Notes           string `json:"notes"`
}

// TimelineConnectionInput describes a new relationship.
type TimelineConnectionInput struct {
	FromEntryID     string `json:"fromEntryId"`
	ToEntryID       string `json:"toEntryId"`
	Relationship    string `json:"relationship"`
	Provenance      string `json:"provenance"`
	SourceReference string `json:"sourceReference"`
	Confirmed       bool   `json:"confirmed"`
	Notes           string `json:"notes"`
}

// ValidateTimelineConnection rejects invalid relationships
// and unsupported provenance claims.
func ValidateTimelineConnection(
	input TimelineConnectionInput,
) error {
	if input.FromEntryID == "" ||
		input.ToEntryID == "" ||
		input.FromEntryID == input.ToEntryID {
		return fmt.Errorf("invalid connection endpoints")
	}

	switch input.Relationship {
	case "continues", "prequel", "sequel",
		"tie_in", "crossover", "spin_off",
		"alternate_universe":
	default:
		return fmt.Errorf("invalid relationship")
	}

	switch input.Provenance {
	case "manual":
	case "curated":
		if strings.TrimSpace(input.SourceReference) == "" {
			return fmt.Errorf("curated connection requires a source")
		}
	case "metadata":
		if input.Confirmed {
			return fmt.Errorf("metadata suggestions require manual confirmation")
		}
	default:
		return fmt.Errorf("invalid connection provenance")
	}

	if !utf8.ValidString(input.SourceReference) ||
		utf8.RuneCountInString(input.SourceReference) > 2000 ||
		strings.ContainsRune(input.SourceReference, 0) {
		return fmt.Errorf("invalid source reference")
	}

	if !utf8.ValidString(input.Notes) ||
		utf8.RuneCountInString(input.Notes) > 10000 ||
		strings.ContainsRune(input.Notes, 0) {
		return fmt.Errorf("invalid connection notes")
	}

	return nil
}

// AddTimelineConnection creates a validated relationship
// without modifying the underlying books or reading order.
func AddTimelineConnection(
	db *sql.DB,
	timelineID string,
	input TimelineConnectionInput,
) (string, error) {
	if err := ValidateTimelineConnection(input); err != nil {
		return "", err
	}

	id, err := newTimelineID()
	if err != nil {
		return "", err
	}

	tx, err := db.Begin()
	if err != nil {
		return "", err
	}

	defer tx.Rollback()

	var endpoints int

	err = tx.QueryRow(`
SELECT COUNT(*)
FROM reading_timeline_entries
WHERE timeline_id = ?
  AND id IN (?, ?)
`,
		timelineID,
		input.FromEntryID,
		input.ToEntryID,
	).Scan(&endpoints)

	if err != nil {
		return "", err
	}

	if endpoints != 2 {
		return "", fmt.Errorf("connection endpoints must belong to the same timeline")
	}

	var duplicate bool

	err = tx.QueryRow(`
SELECT EXISTS (
    SELECT 1
    FROM reading_timeline_connections
    WHERE timeline_id = ?
      AND from_entry_id = ?
      AND to_entry_id = ?
      AND relationship = ?
)
`, timelineID, input.FromEntryID,
		input.ToEntryID, input.Relationship,
	).Scan(&duplicate)

	if err != nil {
		return "", err
	}

	if duplicate {
		return "", fmt.Errorf("timeline connection already exists")
	}

	var count int

	err = tx.QueryRow(`
SELECT COUNT(*)
FROM reading_timeline_connections
WHERE timeline_id = ?
`, timelineID).Scan(&count)

	if err != nil {
		return "", err
	}

	if count >= 50000 {
		return "", fmt.Errorf("timeline connection limit reached")
	}

	_, err = tx.Exec(`
INSERT INTO reading_timeline_connections (
    id, timeline_id,
    from_entry_id, to_entry_id,
    relationship, provenance,
    source_reference, confirmed, notes
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
		id,
		timelineID,
		input.FromEntryID,
		input.ToEntryID,
		input.Relationship,
		input.Provenance,
		input.SourceReference,
		input.Confirmed,
		input.Notes,
	)

	if err != nil {
		return "", err
	}

	_, err = tx.Exec(`
UPDATE reading_timelines
SET updated_at = unixepoch()
WHERE id = ?
`, timelineID)

	if err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return id, nil
}

// ListTimelineConnections retrieves all explicit relationships
// for graph rendering in one indexed query.
func ListTimelineConnections(
	db *sql.DB,
	timelineID string,
) ([]TimelineConnection, error) {
	rows, err := db.Query(`
SELECT
    id, timeline_id,
    from_entry_id, to_entry_id,
    relationship, provenance,
    source_reference, confirmed, notes
FROM reading_timeline_connections
WHERE timeline_id = ?
ORDER BY from_entry_id, to_entry_id, relationship, id
`, timelineID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	connections := make([]TimelineConnection, 0)

	for rows.Next() {
		var connection TimelineConnection

		if err := rows.Scan(
			&connection.ID,
			&connection.TimelineID,
			&connection.FromEntryID,
			&connection.ToEntryID,
			&connection.Relationship,
			&connection.Provenance,
			&connection.SourceReference,
			&connection.Confirmed,
			&connection.Notes,
		); err != nil {
			return nil, err
		}

		connections = append(connections, connection)
	}

	return connections, rows.Err()
}

// RemoveTimelineConnection deletes a relationship while
// preserving both entries and their reading progress.
func RemoveTimelineConnection(
	db *sql.DB,
	timelineID, connectionID string,
) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	result, err := tx.Exec(`
DELETE FROM reading_timeline_connections
WHERE id = ?
  AND timeline_id = ?
`, connectionID, timelineID)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return sql.ErrNoRows
	}

	_, err = tx.Exec(`
UPDATE reading_timelines
SET updated_at = unixepoch()
WHERE id = ?
`, timelineID)

	if err != nil {
		return err
	}

	return tx.Commit()
}
