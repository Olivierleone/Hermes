package offline

import (
	"context"
	"fmt"
	"strings"
)

// ReprintEvidence is membership evidence, never a physical page location.
// Explicit variant relationships are retained, not silently canonicalized.
type ReprintEvidence struct {
	LinkID        int64  `json:"linkId"`
	OriginIssueID int64  `json:"originIssueId"`
	OriginStoryID *int64 `json:"originStoryId"`
	TargetStoryID *int64 `json:"targetStoryId"`
	VariantOfID   *int64 `json:"variantOfId"`
	OriginType    string `json:"originType"`
	TargetType    string `json:"targetType"`
	Notes         string `json:"notes"`
	Kind          string `json:"kind"`
}

func reprintKind(origin, target string, originStory, targetStory *int64, notes string) string {
	origin = strings.ToLower(strings.TrimSpace(origin))
	target = strings.ToLower(strings.TrimSpace(target))
	if origin == "cover" || target == "cover" {
		return "cover_only"
	}
	if originStory == nil && targetStory == nil && strings.TrimSpace(notes) == "" {
		return "issue"
	}
	if origin == "comic story" && target == "comic story" {
		return "story"
	}
	return "unspecified"
}

// ListReprintEvidence queries both edition and target-story links. It deliberately
// does not choose an edition by relationship count or infer story completeness.
func (p *Provider) ListReprintEvidence(ctx context.Context, editionID int64) ([]ReprintEvidence, error) {
	if editionID <= 0 {
		return nil, fmt.Errorf("invalid edition")
	}
	rows, err := p.db.QueryContext(ctx, `SELECT r.id,COALESCE(r.origin_issue_id,o.issue_id),r.origin_id,r.target_id,i.variant_of_id,COALESCE(ot.name,''),COALESCE(tt.name,''),COALESCE(r.notes,'')
 FROM reprints r LEFT JOIN stories o ON o.id=r.origin_id LEFT JOIN stories t ON t.id=r.target_id
 JOIN issues i ON i.id=COALESCE(r.origin_issue_id,o.issue_id)
 LEFT JOIN story_types ot ON ot.id=o.type_id LEFT JOIN story_types tt ON tt.id=t.type_id
 WHERE (r.target_issue_id=? OR r.target_id IN(SELECT id FROM stories WHERE issue_id=?)) AND i.id<>?
 ORDER BY r.id LIMIT 10001`, editionID, editionID, editionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []ReprintEvidence{}
	for rows.Next() {
		var e ReprintEvidence
		if err = rows.Scan(&e.LinkID, &e.OriginIssueID, &e.OriginStoryID, &e.TargetStoryID, &e.VariantOfID, &e.OriginType, &e.TargetType, &e.Notes); err != nil {
			return nil, err
		}
		e.Kind = reprintKind(e.OriginType, e.TargetType, e.OriginStoryID, e.TargetStoryID, e.Notes)
		result = append(result, e)
		if len(result) > 10000 {
			return nil, fmt.Errorf("reprint evidence limit exceeded")
		}
	}
	return result, rows.Err()
}
