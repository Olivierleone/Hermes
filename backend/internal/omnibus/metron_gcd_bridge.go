package omnibus

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

func needsGCDCollectionBridge(contents []IssueReference) bool {
	for _, ref := range contents {
		if ref.RunVolume == nil ||
			(ref.NumberKind != "" && ref.NumberKind != "issue") {
			return true
		}
	}
	return false
}

func gcdBridgeEligible(ref IssueReference) bool {
	return ref.VariantOfID == "" &&
		ref.CollectionRole != "cover_only" &&
		(ref.NumberKind == "" || ref.NumberKind == "issue")
}

func gcdBridgeText(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func gcdBridgeMatches(
	issue IssueReference,
	ref MetronSeriesReference,
) bool {
	return issue.GCDID != "" &&
		issue.GCDID == ref.GCDID &&
		issue.StartYear != nil &&
		*issue.StartYear >= 1800 &&
		*issue.StartYear <= 2199 &&
		*issue.StartYear == ref.StartYear &&
		ref.RunVolume > 0 &&
		(issue.RunVolume == nil || *issue.RunVolume == ref.RunVolume) &&
		gcdBridgeText(issue.Series) != "" &&
		gcdBridgeText(issue.Series) == gcdBridgeText(ref.Series) &&
		numberedReferenceNumber(issue.Number) != "" &&
		numberedReferenceNumber(issue.Number) ==
			numberedReferenceNumber(ref.Number)
}

func gcdBridgeExpected(
	contents []IssueReference,
) (map[string]IssueReference, error) {
	if len(contents) < 2 ||
		len(contents) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	expected := make(map[string]IssueReference)

	for _, issue := range contents {
		if !gcdBridgeEligible(issue) {
			continue
		}

		id, err := strconv.ParseInt(issue.GCDID, 10, 64)

		if err != nil || id < 1 ||
			issue.StartYear == nil ||
			*issue.StartYear < 1800 ||
			*issue.StartYear > 2199 ||
			gcdBridgeText(issue.Series) == "" ||
			numberedReferenceNumber(issue.Number) == "" {
			return nil, fmt.Errorf("missing GCD collection identity")
		}

		if _, exists := expected[issue.GCDID]; exists {
			return nil, fmt.Errorf("duplicate GCD collection identity")
		}

		expected[issue.GCDID] = issue
	}

	if len(expected) < 2 {
		return nil, fmt.Errorf("insufficient eligible GCD issues")
	}

	return expected, nil
}

func validateGCDCollectionArtwork(
	contents []IssueReference,
	refs []MetronSeriesReference,
) error {
	expected, err := gcdBridgeExpected(contents)
	if err != nil {
		return err
	}
	if len(expected) != len(refs) {
		return fmt.Errorf("incomplete eligible collection artwork")
	}

	seen := make(map[int]bool)
	matched := make(map[string]bool)
	seriesIDs := make(map[string]int)

	for _, ref := range refs {
		if ref.MetronID < 1 || ref.SeriesID < 1 ||
			seen[ref.MetronID] || ref.CanonicalID != "" ||
			ref.Source != "metron" {
			return fmt.Errorf("invalid collection artwork reference")
		}

		matches := 0
		var matchedID string

		for id, issue := range expected {
			if gcdBridgeMatches(issue, ref) ||
				collectionSeriesFallbackMatches(issue, ref) {
				matches++
				matchedID = id
			}
		}

		if matches != 1 || matched[matchedID] {
			return fmt.Errorf("ambiguous collection artwork identity")
		}

		key := fmt.Sprintf("%s:%d",
			gcdBridgeText(ref.Series), ref.StartYear)

		if previous, ok := seriesIDs[key]; ok &&
			previous != ref.SeriesID {
			return fmt.Errorf("ambiguous collection series")
		}

		seriesIDs[key] = ref.SeriesID
		matched[matchedID] = true
		seen[ref.MetronID] = true
	}

	_, err = NewArtworkMatcher(refs)
	return err
}

func (p *MetronHashProvider) resolveGCDCollection(
	ctx context.Context,
	contents []IssueReference,
	requireArtwork bool,
) ([]MetronSeriesReference, error) {
	expected, err := gcdBridgeExpected(contents)
	if err != nil {
		return nil, err
	}

	type groupKey struct {
		Series string
		Year   int
	}

	groups := make(map[groupKey][]IssueReference)
	var order []groupKey

	for _, issue := range contents {
		if !gcdBridgeEligible(issue) {
			continue
		}

		key := groupKey{
			Series: gcdBridgeText(issue.Series),
			Year:   *issue.StartYear,
		}

		if _, exists := groups[key]; !exists {
			order = append(order, key)
		}

		groups[key] = append(groups[key], issue)
	}

	if len(groups) > MaxMetronCollectionSeries {
		return nil, ErrLimit
	}

	resolved := make(map[string]MetronSeriesReference)
	seenMetron := make(map[int]bool)

	for _, key := range order {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		issues := groups[key]

		ids, err := p.searchCollectionSeries(
			ctx,
			metronCollectionGroup{
				Series: issues[0].Series,
				Year:   key.Year,
				Volume: 0,
			},
		)
		if err != nil {
			return nil, err
		}

		candidates := make(map[string][]MetronSeriesReference)

		for _, seriesID := range ids {
			refs, err := p.ListSeriesReferences(ctx, seriesID)
			if err != nil {
				return nil, err
			}

			for _, ref := range refs {
				for _, issue := range issues {
					exact := gcdBridgeMatches(issue, ref)
					fallback := requireArtwork &&
						len(ids) == 1 &&
						collectionSeriesFallbackMatches(issue, ref)

					if !exact && !fallback {
						continue
					}

					ref.CanonicalID = ""
					candidates[issue.GCDID] = append(
						candidates[issue.GCDID], ref,
					)
				}
			}
		}

		for _, issue := range issues {
			matches := candidates[issue.GCDID]

			if len(matches) != 1 ||
				seenMetron[matches[0].MetronID] {
				return nil, fmt.Errorf("unresolved or ambiguous GCD identity")
			}

			resolved[issue.GCDID] = matches[0]
			seenMetron[matches[0].MetronID] = true
		}
	}

	result := make([]MetronSeriesReference, 0, len(expected))

	// Preserve the original collection metadata order.
	for _, issue := range contents {
		if ref, exists := resolved[issue.GCDID]; exists {
			result = append(result, ref)
		}
	}

	if len(result) != len(expected) {
		return nil, fmt.Errorf("incomplete GCD collection resolution")
	}

	if requireArtwork {
		if err := validateGCDCollectionArtwork(contents, result); err != nil {
			return nil, err
		}
	}

	return result, nil
}
