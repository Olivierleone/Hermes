package omnibus

import "strings"

type acceptanceIdentityKey struct {
	Series string
	Number string
	Year   int
	Volume int
}

func makeAcceptanceIdentityKey(
	series, number string,
	year, volume int,
) (acceptanceIdentityKey, bool) {
	key := acceptanceIdentityKey{
		Series: strings.ToLower(
			strings.Join(strings.Fields(series), " "),
		),
		Number: numberedReferenceNumber(number),
		Year:   year,
		Volume: volume,
	}

	valid := key.Series != "" &&
		key.Number != "" &&
		year >= 1800 &&
		year <= 2199 &&
		volume >= 1

	return key, valid
}

// ResolveAcceptanceCanonicalIDs establishes local identity
// correspondences for shadow-mode evaluation.
//
// It performs no network requests, archive reads or writes.
// External canonical IDs are deliberately ignored.
func ResolveAcceptanceCanonicalIDs(
	external []MetronSeriesReference,
	internal map[string]IssueReference,
) (map[int]string, error) {
	if len(external) > MaxMetronSeriesReferences ||
		len(internal) > 2000 {
		return nil, ErrLimit
	}

	internalIndex := make(
		map[acceptanceIdentityKey][]string,
	)

	for id, issue := range internal {
		if id == "" ||
			issue.StartYear == nil ||
			issue.RunVolume == nil ||
			issue.VariantOfID != "" ||
			issue.CollectionRole == "cover_only" ||
			(issue.NumberKind != "" &&
				issue.NumberKind != "issue") {
			continue
		}

		key, valid := makeAcceptanceIdentityKey(
			issue.Series,
			issue.Number,
			*issue.StartYear,
			*issue.RunVolume,
		)

		if valid {
			internalIndex[key] = append(
				internalIndex[key], id,
			)
		}
	}

	externalCounts := make(map[int]int)
	keyCounts := make(map[acceptanceIdentityKey]int)

	for _, ref := range external {
		if ref.MetronID <= 0 {
			continue
		}

		externalCounts[ref.MetronID]++

		key, valid := makeAcceptanceIdentityKey(
			ref.Series,
			ref.Number,
			ref.StartYear,
			ref.RunVolume,
		)

		if valid {
			keyCounts[key]++
		}
	}

	result := make(map[int]string)

	for _, ref := range external {
		if ref.MetronID <= 0 ||
			externalCounts[ref.MetronID] != 1 {
			continue
		}

		key, valid := makeAcceptanceIdentityKey(
			ref.Series,
			ref.Number,
			ref.StartYear,
			ref.RunVolume,
		)

		if !valid || keyCounts[key] != 1 {
			continue
		}

		matches := internalIndex[key]

		if len(matches) == 1 {
			result[ref.MetronID] = matches[0]
		}
	}

	return result, nil
}
