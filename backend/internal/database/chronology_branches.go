package database

import (
	"database/sql"
	"strings"
)

// ChronologyBranch describes a documented link from a
// visible story to a story in another fictional continuity.
//
// A relationship is not automatically a divergence event.
type ChronologyBranch struct {
	Connection ChronologyConnection `json:"connection"`

	AnchorPlacementID string `json:"anchorPlacementId"`
	TargetPlacementID string `json:"targetPlacementId"`

	TargetContinuityID   string `json:"targetContinuityId"`
	TargetContinuityName string `json:"targetContinuityName"`
	TargetUniverseID     string `json:"targetUniverseId"`
	TargetCalendar       string `json:"targetCalendar"`

	TargetTitle         string `json:"targetTitle"`
	TargetFictionalYear *int   `json:"targetFictionalYear"`
	TargetDateLabel     string `json:"targetDateLabel"`
	TargetPrecision     string `json:"targetPrecision"`

	Incoming bool `json:"incoming"`
}

// maxChronologyBranches bounds relationship discovery
// independently of the number of stored continuities.
const maxChronologyBranches = 200

// listChronologyBranches finds relationships incident to
// visible placements using the existing endpoint indexes.
//
// Both incoming and outgoing relationships are preserved.
// Source confidence, direction and calendar remain explicit.
func listChronologyBranches(
	tx *sql.Tx,
	continuityID string,
	nodes []ChronologyNode,
) ([]ChronologyBranch, bool, error) {
	result := make([]ChronologyBranch, 0)

	if len(nodes) == 0 {
		return result, false, nil
	}

	placeholders := strings.TrimSuffix(
		strings.Repeat("?,", len(nodes)),
		",",
	)

	args := make([]any, 0, len(nodes)*2+2)

	for _, node := range nodes {
		args = append(args, node.ID)
	}

	for _, node := range nodes {
		args = append(args, node.ID)
	}

	args = append(
		args,
		continuityID,
		maxChronologyBranches+1,
	)

	rows, err := tx.Query(`
WITH incident AS (
    SELECT
        id,
        from_placement_id AS anchor_id,
        to_placement_id AS target_id,
        0 AS incoming

    FROM chronology_connections

    WHERE from_placement_id IN (`+placeholders+`)

    UNION ALL

    SELECT
        id,
        to_placement_id AS anchor_id,
        from_placement_id AS target_id,
        1 AS incoming

    FROM chronology_connections

    WHERE to_placement_id IN (`+placeholders+`)
)

SELECT
    c.id,
    c.from_placement_id,
    c.to_placement_id,
    c.relationship,
    c.source_id,
    c.source_reference,
    c.confidence,
    c.notes,

    i.anchor_id,
    p.id,

    reality.id,
    reality.name,
    reality.universe_id,
    reality.calendar,

    p.title,
    p.fictional_start_year,
    p.date_label,
    p.precision,

    i.incoming

FROM incident i

JOIN chronology_connections c
    ON c.id = i.id

JOIN chronology_placements p
    ON p.id = i.target_id

JOIN universe_continuities reality
    ON reality.id = p.continuity_id

WHERE p.continuity_id <> ?
  AND c.relationship IN (
      'alternate_universe',
      'crossover'
  )

ORDER BY
    i.anchor_id,
    reality.name COLLATE NOCASE,
    p.id,
    c.id

LIMIT ?
`, args...)

	if err != nil {
		return nil, false, err
	}

	defer rows.Close()

	for rows.Next() {
		var branch ChronologyBranch
		c := &branch.Connection

		if err := rows.Scan(
			&c.ID,
			&c.FromPlacementID,
			&c.ToPlacementID,
			&c.Relationship,
			&c.SourceID,
			&c.SourceReference,
			&c.Confidence,
			&c.Notes,

			&branch.AnchorPlacementID,
			&branch.TargetPlacementID,

			&branch.TargetContinuityID,
			&branch.TargetContinuityName,
			&branch.TargetUniverseID,
			&branch.TargetCalendar,

			&branch.TargetTitle,
			&branch.TargetFictionalYear,
			&branch.TargetDateLabel,
			&branch.TargetPrecision,

			&branch.Incoming,
		); err != nil {
			return nil, false, err
		}

		result = append(result, branch)
	}

	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	truncated := len(result) > maxChronologyBranches

	if truncated {
		result = result[:maxChronologyBranches]
	}

	return result, truncated, nil
}
