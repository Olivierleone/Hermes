package omnibus

import "fmt"

// EnrichAcceptanceGCDVolumes returns a temporary copy of
// internal identities enriched by unique external GCD evidence.
// Persisted canonical identities remain unchanged.
func EnrichAcceptanceGCDVolumes(
	internal map[string]IssueReference,
	external []MetronSeriesReference,
) (map[string]IssueReference, error) {
	if len(internal) > 2000 ||
		len(external) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	result := make(map[string]IssueReference, len(internal))
	byGCD := make(map[string][]MetronSeriesReference)
	internalCounts := make(map[string]int)
	externalCounts := make(map[int]int)

	for _, ref := range external {
		externalCounts[ref.MetronID]++

		if ref.GCDID != "" {
			byGCD[ref.GCDID] = append(
				byGCD[ref.GCDID], ref,
			)
		}
	}

	for _, issue := range internal {
		if issue.GCDID != "" {
			internalCounts[issue.GCDID]++
		}
	}

	for id, issue := range internal {
		result[id] = issue

		if id == "" {
			return nil, fmt.Errorf("empty canonical identity")
		}

		if issue.RunVolume != nil ||
			!gcdBridgeEligible(issue) ||
			issue.GCDID == "" ||
			internalCounts[issue.GCDID] != 1 {
			continue
		}

		matches := byGCD[issue.GCDID]

		if len(matches) != 1 {
			continue
		}

		ref := matches[0]

		if ref.MetronID < 1 ||
			ref.SeriesID < 1 ||
			ref.Source != "metron" ||
			externalCounts[ref.MetronID] != 1 ||
			!gcdBridgeMatches(issue, ref) {
			continue
		}

		volume := ref.RunVolume
		issue.RunVolume = &volume
		result[id] = issue
	}

	return result, nil
}
