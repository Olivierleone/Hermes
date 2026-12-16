package omnibus

import (
	"context"
	"fmt"
	"strings"
)

// ResolveIssueIdentity resolves a standalone comic using
// an explicit series name, starting year, volume and issue number.
//
// Ambiguous and incomplete identities are rejected.
// This does not establish page locations or character variants.
func (p *MetronHashProvider) ResolveIssueIdentity(
	ctx context.Context,
	issue IssueReference,
) (MetronSeriesReference, error) {
	var empty MetronSeriesReference

	if p == nil {
		return empty, ErrMetronDisabled
	}

	series := strings.TrimSpace(issue.Series)
	number := numberedReferenceNumber(issue.Number)

	if series == "" ||
		number == "" ||
		issue.StartYear == nil ||
		issue.RunVolume == nil ||
		*issue.StartYear < 1800 ||
		*issue.StartYear > 2199 ||
		*issue.RunVolume < 1 ||
		issue.VariantOfID != "" ||
		issue.CollectionRole == "cover_only" ||
		(issue.NumberKind != "" &&
			issue.NumberKind != "issue") {
		return empty, fmt.Errorf(
			"insufficient standalone issue identity",
		)
	}

	group := metronCollectionGroup{
		Series:  series,
		Year:    *issue.StartYear,
		Volume:  *issue.RunVolume,
		Numbers: []string{number},
	}

	refs, err := p.cachedIdentitySeries(ctx, group)

	if err != nil {
		return empty, err
	}

	var selected []MetronSeriesReference

	for _, ref := range refs {
		if numberedReferenceNumber(ref.Number) == number {
			selected = append(selected, ref)
		}
	}
	if len(selected) != 1 ||
		selected[0].MetronID < 1 {

		return empty, fmt.Errorf(
			"unresolved standalone issue identity",
		)
	}

	result := selected[0]
	result.CanonicalID = ""

	return result, nil
}
