package database

import (
	"database/sql"
	"strings"
)

// listVisibleChronologyConnections retrieves documented
// relationships whose endpoints are both present on the
// current chronology page.
//
// Relationships are retrieved inside the same transaction
// as the displayed placements for snapshot consistency.
func listVisibleChronologyConnections(
	tx *sql.Tx,
	nodes []ChronologyNode,
) ([]ChronologyConnection, error) {
	result := make([]ChronologyConnection, 0)

	if len(nodes) < 2 {
		return result, nil
	}

	placeholders := strings.TrimSuffix(
		strings.Repeat("?,", len(nodes)),
		",",
	)

	args := make([]any, 0, len(nodes)*2)

	for _, node := range nodes {
		args = append(args, node.ID)
	}

	for _, node := range nodes {
		args = append(args, node.ID)
	}

	rows, err := tx.Query(`
SELECT
    id,
    from_placement_id,
    to_placement_id,
    relationship,
    source_id,
    source_reference,
    confidence,
    notes

FROM chronology_connections

WHERE from_placement_id IN (`+placeholders+`)
  AND to_placement_id IN (`+placeholders+`)

ORDER BY
    from_placement_id,
    to_placement_id,
    relationship,
    id
`, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var connection ChronologyConnection

		if err := rows.Scan(
			&connection.ID,
			&connection.FromPlacementID,
			&connection.ToPlacementID,
			&connection.Relationship,
			&connection.SourceID,
			&connection.SourceReference,
			&connection.Confidence,
			&connection.Notes,
		); err != nil {
			return nil, err
		}

		result = append(result, connection)
	}

	return result, rows.Err()
}
