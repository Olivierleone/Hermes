package offline

import (
	"context"
	"fmt"
	"strings"

	"hermes/internal/database"
)

type CollectionOrigin struct {
	GCDID int64
	Comic database.ComicReference
}

// ListCollectionOrigins reconstructs eligible original issue
// identities without changing persisted collection metadata.
func (p *Provider) ListCollectionOrigins(
	ctx context.Context,
	editionID int64,
) ([]CollectionOrigin, error) {
	if editionID < 1 {
		return nil, fmt.Errorf("invalid collection edition")
	}

	links, err := p.ListReprints(ctx, editionID)
	if err != nil {
		return nil, err
	}

	coverage, err := p.ListStoryCoverage(ctx, editionID)
	if err != nil {
		return nil, err
	}

	complete := make(map[int64]bool)
	for _, item := range coverage {
		if item.Complete() {
			complete[item.IssueID] = true
		}
	}

	seen := make(map[int64]bool)
	result := make([]CollectionOrigin, 0)

	for _, link := range links {
		if link.OriginIssueID < 1 ||
			(!link.WholeIssue && !complete[link.OriginIssueID]) ||
			link.StartYearUncertain ||
			link.OriginalVariant ||
			strings.EqualFold(strings.TrimSpace(link.Format), "collected edition") ||
			link.StartYear == nil ||
			*link.StartYear < 1 ||
			*link.StartYear > 9999 ||
			strings.TrimSpace(link.Number) == "" ||
			normalizeEditionNumber(link.Number) == "" ||
			strings.Contains(normalizeText(link.Series), "omnibus") ||
			seen[link.OriginIssueID] {
			continue
		}

		kind := "issue"
		if strings.HasSuffix(normalizeText(link.Series), " annual") {
			kind = "annual"
		}

		var publicationYear *int
		if year := editionYear(link.Date); year > 0 {
			publicationYear = &year
		}

		result = append(result, CollectionOrigin{
			GCDID: link.OriginIssueID,
			Comic: database.ComicReference{
				Series:          link.Series,
				Number:          link.Number,
				NumberKind:      kind,
				Publisher:       link.Publisher,
				StartYear:       link.StartYear,
				PublicationYear: publicationYear,
			},
		})

		seen[link.OriginIssueID] = true

		if len(result) > 2000 {
			return nil, fmt.Errorf("collection origin limit exceeded")
		}
	}

	return result, nil
}
