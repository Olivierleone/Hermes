package characterindex

import (
	"fmt"
	"strconv"

	"hermes/internal/omnibus"
)

// IssueIdentity preserves an explicit catalog-to-provider
// relationship. Generic artwork is not identity evidence.
type IssueIdentity struct {
	GCDID    string `json:"gcdId"`
	MetronID int    `json:"metronId"`
}

func eligibleIdentityReference(ref omnibus.IssueReference) bool {
	return ref.VariantOfID == "" &&
		ref.CollectionRole != "cover_only" &&
		(ref.NumberKind == "" || ref.NumberKind == "issue")
}

func canonicalGCDID(value string) (string, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return "", fmt.Errorf("invalid GCD issue identity")
	}

	return strconv.FormatInt(id, 10), nil
}

// BuildIssueIdentities joins explicit provider identities
// by GCD ID, never by slice position or artwork similarity.
func BuildIssueIdentities(
	contents []omnibus.IssueReference,
	resolved []omnibus.MetronSeriesReference,
) ([]IssueIdentity, error) {
	if len(contents) < 1 || len(contents) > 2000 ||
		len(resolved) < 1 || len(resolved) > 2000 {
		return nil, fmt.Errorf("invalid identity bridge size")
	}

	expected := make(map[string]bool)
	order := make([]string, 0, len(contents))

	for _, ref := range contents {
		if !eligibleIdentityReference(ref) {
			continue
		}

		id, err := canonicalGCDID(ref.GCDID)
		if err != nil {
			return nil, err
		}

		if expected[id] {
			return nil, fmt.Errorf("duplicate catalog identity")
		}

		expected[id] = true
		order = append(order, id)
	}

	if len(expected) == 0 || len(expected) != len(resolved) {
		return nil, fmt.Errorf("incomplete identity bridge")
	}

	matched := make(map[string]int)
	seenMetron := make(map[int]bool)

	for _, ref := range resolved {
		id, err := canonicalGCDID(ref.GCDID)
		if err != nil {
			return nil, err
		}

		if ref.Source != "metron" ||
			ref.MetronID < 1 ||
			ref.SeriesID < 1 ||
			!expected[id] ||
			matched[id] != 0 ||
			seenMetron[ref.MetronID] {
			return nil, fmt.Errorf("conflicting provider identity")
		}

		matched[id] = ref.MetronID
		seenMetron[ref.MetronID] = true
	}

	result := make([]IssueIdentity, 0, len(order))

	for _, id := range order {
		metronID := matched[id]
		if metronID < 1 {
			return nil, fmt.Errorf("missing provider identity")
		}

		result = append(result, IssueIdentity{
			GCDID:    id,
			MetronID: metronID,
		})
	}

	return result, nil
}
