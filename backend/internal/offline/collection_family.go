package offline

import (
	"strconv"
	"strings"
)

// ResolveCollectionFamily proposes a collection family independently
// of its exact printing. It does not establish identical contents
// or authorize automatic persistence.
func ResolveCollectionFamily(
	request EditionRequest,
	candidates []Edition,
) EditionResolution {
	unresolved := EditionResolution{
		Status: "uncertain",
		Reason: "collection family not established",
	}

	series := normalizeEditionTitle(request.Series)
	publisher := normalizePublisher(request.Publisher)
	number := normalizeEditionNumber(request.Number)

	volume, err := strconv.Atoi(number)

	if err != nil || volume < 1 ||
		series == "" ||
		!strings.Contains(series, "omnibus") ||
		request.Year == nil ||
		*request.Year < 1800 ||
		*request.Year > 2199 ||
		len(candidates) >= 200 {
		return unresolved
	}

	// Infer a missing publisher only when all exact-title
	// collected-edition candidates agree.
	if publisher == "" {
		publishers := make(map[string]bool)

		for _, candidate := range candidates {
			if candidate.ID <= 0 ||
				normalizeEditionTitle(candidate.Series) != series ||
				!strings.EqualFold(strings.TrimSpace(candidate.Format), "collected edition") {
				continue
			}

			value := normalizePublisher(candidate.Publisher)

			if value == "" {
				return unresolved
			}

			publishers[value] = true
		}

		if len(publishers) != 1 {
			return unresolved
		}

		for value := range publishers {
			publisher = value
		}
	}

	compatible := make([]Edition, 0)
	canonical := make(map[int64]Edition)

	for _, candidate := range candidates {
		if candidate.ID <= 0 ||
			normalizeEditionTitle(candidate.Series) != series ||
			normalizePublisher(candidate.Publisher) != publisher ||
			normalizeEditionNumber(candidate.Number) != number ||
			!strings.EqualFold(strings.TrimSpace(candidate.Format), "collected edition") {
			continue
		}

		compatible = append(compatible, candidate)

		if candidate.VariantOfID == nil {
			canonical[candidate.ID] = candidate
		}
	}

	if len(canonical) != 1 {
		unresolved.Reason = "missing or competing canonical families"
		return unresolved
	}

	var selected Edition

	for _, candidate := range canonical {
		selected = candidate
	}

	nearbyPrinting := false

	for _, candidate := range compatible {
		if candidate.VariantOfID != nil &&
			*candidate.VariantOfID != selected.ID {
			unresolved.Reason = "conflicting variant family"
			return unresolved
		}

		year := editionYear(candidate.Date)

		if year < 1800 || year > 2199 {
			continue
		}

		difference := year - *request.Year

		if difference >= -1 && difference <= 1 {
			nearbyPrinting = true
		}
	}

	if !nearbyPrinting {
		unresolved.Reason = "no nearby documented printing"
		return unresolved
	}

	return EditionResolution{
		Status:  "family_candidate",
		Edition: &selected,
		Reason:  "unique numbered collection family; exact printing unverified",
	}
}
