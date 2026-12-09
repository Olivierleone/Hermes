package offline

import (
	"regexp"
	"strconv"
	"strings"
)

// EditionRequest describes locally extracted edition metadata.
type EditionRequest struct {
	Series    string
	Publisher string
	Number    string
	Year      *int
}

// EditionResolution describes a conservative catalog match.
type EditionResolution struct {
	Status  string
	Edition *Edition
	Reason  string
}

// normalizeText normalizes case and insignificant whitespace.
func normalizeText(value string) string {
	return strings.ToLower(
		strings.Join(strings.Fields(value), " "),
	)
}

// normalizeEditionTitle handles insignificant catalog title
// punctuation without removing volume or edition identities.
func normalizeEditionTitle(value string) string {
	value = normalizeText(value)

	value = strings.NewReplacer(
		":", " ",
		"-", " ",
		"–", " ",
		"—", " ",
		"’", "'",
		",", " ",
	).Replace(value)

	value = normalizeText(value)
	value = strings.TrimPrefix(value, "the ")

	return value
}

// normalizePublisher handles common equivalent publisher names.
func normalizePublisher(value string) string {
	value = normalizeText(value)

	switch value {
	case "marvel comics", "marvel entertainment", "marvel entertainment, inc.", "marvel entertainment, llc":
		return "marvel"
	case "dc comics", "dc entertainment":
		return "dc"
	default:
		return value
	}
}

// editionPrintingSuffix recognizes explicit printing labels
// without stripping arbitrary issue or volume qualifiers.
var editionPrintingSuffix = regexp.MustCompile(
	`^([0-9]+)\s*\[(first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth|[0-9]+(?:st|nd|rd|th)) (edition|printing)\]$`,
)

// normalizeEditionNumber normalizes edition numbers without
// interpreting unknown values as numbered volumes.
func normalizeEditionNumber(value string) string {
	value = normalizeText(value)
	value = strings.TrimPrefix(value, "#")

	if match := editionPrintingSuffix.FindStringSubmatch(value); len(match) > 1 {
		value = match[1]
	}

	switch value {
	case "", "none", "[nn]", "nn":
		return ""
	}

	if n, err := strconv.Atoi(value); err == nil {
		return strconv.Itoa(n)
	}

	return value
}

// editionYear extracts a known publication year without
// requiring a complete or valid calendar date.
func editionYear(value string) int {
	if len(value) < 4 {
		return 0
	}

	year, err := strconv.Atoi(value[:4])

	if err != nil || year < 1 || year > 9999 {
		return 0
	}

	return year
}

// ResolveEdition identifies one canonical catalog edition
// without guessing between conflicting volumes or publishers.
//
// A year discrepancy remains unresolved rather than silently
// selecting an unrelated printing.
func ResolveEdition(
	request EditionRequest,
	candidates []Edition,
) EditionResolution {
	series := normalizeEditionTitle(request.Series)
	publisher := normalizePublisher(request.Publisher)
	number := normalizeEditionNumber(request.Number)

	if series == "" || publisher == "" {
		return EditionResolution{
			Status: "uncertain",
			Reason: "missing series or publisher",
		}
	}

	if len(candidates) >= 200 {
		return EditionResolution{
			Status: "uncertain",
			Reason: "candidate limit reached",
		}
	}

	canonical := make(map[int64]Edition)

	for _, candidate := range candidates {
		if candidate.ID <= 0 ||
			normalizeEditionTitle(candidate.Series) != series ||
			normalizePublisher(candidate.Publisher) != publisher {
			continue
		}

		if candidate.VariantOfID != nil {
			continue
		}

		if normalizeEditionNumber(candidate.Number) != number {
			continue
		}

		canonical[candidate.ID] = candidate
	}

	// Accept a local volume-one label for a uniquely
	// identified unnumbered collected edition.
	if len(canonical) == 0 && number == "1" && request.Year != nil {
		compatible := make(map[int64]Edition)

		for _, candidate := range candidates {
			if candidate.ID <= 0 ||
				candidate.VariantOfID != nil ||
				normalizeEditionTitle(candidate.Series) != series ||
				normalizePublisher(candidate.Publisher) != publisher {
				continue
			}

			compatible[candidate.ID] = candidate
		}

		if len(compatible) == 1 {
			for id, candidate := range compatible {
				if normalizeEditionNumber(candidate.Number) == "" &&
					editionYear(candidate.Date) == *request.Year {
					canonical[id] = candidate
				}
			}
		}
	}

	if len(canonical) == 0 {
		return EditionResolution{
			Status: "missing",
			Reason: "no compatible canonical edition",
		}
	}

	matches := make([]Edition, 0)

	for _, candidate := range canonical {
		if request.Year != nil &&
			editionYear(candidate.Date) != *request.Year {
			continue
		}

		matches = append(matches, candidate)
	}

	if len(matches) == 0 {
		return EditionResolution{
			Status: "uncertain",
			Reason: "publication year differs",
		}
	}

	if len(matches) != 1 {
		return EditionResolution{
			Status: "ambiguous",
			Reason: "multiple compatible editions",
		}
	}

	if request.Year == nil {
		return EditionResolution{
			Status: "uncertain",
			Reason: "publication year unavailable",
		}
	}

	selected := matches[0]

	return EditionResolution{
		Status:  "matched",
		Edition: &selected,
		Reason:  "exact series, publisher, number and year",
	}
}
