package omnibus

import (
	"fmt"
	"strings"
)

// FilterMetronCollection selects external references using
// explicitly supplied collected-edition issue numbers.
// It preserves collection order and rejects ambiguous matches.
func FilterMetronCollection(
	references []MetronSeriesReference,
	contents []string,
) ([]MetronSeriesReference, error) {
	if len(contents) == 0 ||
		len(contents) > MaxMetronSeriesReferences ||
		len(references) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	byNumber := make(map[string][]MetronSeriesReference)

	for _, ref := range references {
		number := numberedReferenceNumber(ref.Number)

		if number != "" {
			byNumber[number] = append(byNumber[number], ref)
		}
	}

	result := make(
		[]MetronSeriesReference, 0, len(contents),
	)

	seen := make(map[string]bool)
	seenIDs := make(map[int]bool)

	seriesID := 0

	for _, raw := range contents {
		number := numberedReferenceNumber(raw)

		if strings.TrimSpace(number) == "" || seen[number] {
			return nil, fmt.Errorf(
				"invalid or duplicate collection issue",
			)
		}

		matches := byNumber[number]

		if len(matches) != 1 {
			return nil, fmt.Errorf(
				"collection issue %s has %d matching references",
				number, len(matches),
			)
		}

		ref := matches[0]

		if ref.SeriesID < 1 ||
			ref.MetronID < 1 ||
			seenIDs[ref.MetronID] {
			return nil, fmt.Errorf(
				"invalid external issue identity",
			)
		}

		if seriesID == 0 {
			seriesID = ref.SeriesID
		}

		if seriesID != ref.SeriesID {
			return nil, fmt.Errorf(
				"mixed series collection references",
			)
		}

		seen[number] = true
		seenIDs[ref.MetronID] = true

		result = append(result, ref)
	}

	return result, nil
}
