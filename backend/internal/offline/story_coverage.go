package offline

import (
	"context"
	"fmt"
)

// StoryCoverage describes documented reproduction of
// original comic stories, excluding covers and supplements.
type StoryCoverage struct {
	IssueID    int64
	Reproduced int
	Required   int
}

// Complete reports whether all indexed comic stories
// have qualifying reproduction evidence.
func (s StoryCoverage) Complete() bool {
	return s.Required > 0 &&
		s.Reproduced == s.Required
}

// ListStoryCoverage identifies complete and incomplete
// story reproduction within a catalog collected edition.
//
// Equal, certain page counts and explicit story links
// are required. This does not establish page offsets,
// original cover availability or physical archive contents.
func (p *Provider) ListStoryCoverage(
	ctx context.Context,
	editionID int64,
) ([]StoryCoverage, error) {
	if editionID <= 0 {
		return nil, fmt.Errorf("invalid edition ID")
	}

	rows, err := p.db.QueryContext(ctx, `
WITH linked AS (
    SELECT DISTINCT
        origin.issue_id AS issue_id,
        origin.id AS story_id
    FROM stories target
    JOIN reprints r ON r.target_id = target.id
    JOIN stories origin ON origin.id = r.origin_id
    WHERE target.issue_id = ?
      AND origin.issue_id != target.issue_id
      AND origin.type_id = 19
      AND target.type_id = 19
      AND TRIM(COALESCE(r.notes, '')) = ''
      AND origin.page_count > 0
      AND origin.page_count = target.page_count
      AND COALESCE(origin.page_count_uncertain, 0) = 0
      AND COALESCE(target.page_count_uncertain, 0) = 0
),
coverage AS (
    SELECT
        l.issue_id,
        COUNT(DISTINCT l.story_id) AS reproduced,
        (
            SELECT COUNT(*)
            FROM stories st
            WHERE st.issue_id = l.issue_id
              AND st.type_id = 19
        ) AS required
    FROM linked l
    GROUP BY l.issue_id
)
SELECT
    c.issue_id,
    c.reproduced,
    c.required
FROM coverage c
JOIN issues i ON i.id = c.issue_id
WHERE i.variant_of_id IS NULL
ORDER BY c.issue_id
LIMIT 10001
`, editionID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]StoryCoverage, 0)

	for rows.Next() {
		var item StoryCoverage

		if err := rows.Scan(
			&item.IssueID,
			&item.Reproduced,
			&item.Required,
		); err != nil {
			return nil, err
		}

		result = append(result, item)

		if len(result) > 10000 {
			return nil, fmt.Errorf(
				"story coverage limit exceeded",
			)
		}
	}

	return result, rows.Err()
}
