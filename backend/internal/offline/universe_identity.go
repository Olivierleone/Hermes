package offline

import (
	"context"
	"strings"

	"hermes/internal/database"
)

// CatalogUniverseIdentity describes a provisional universe
// classification supported by an identified catalog edition.
//
// It does not establish fictional continuity membership.
type CatalogUniverseIdentity struct {
	Status      string
	EditionID   int64
	Publisher   string
	Suggestions []database.UniverseSuggestion
}

// resolveCatalogUniverse identifies a unique canonical
// standalone comic using its series, number and publication year.
//
// Collected editions, variants, incomplete identities and
// truncated candidate sets are never automatically accepted.
func resolveCatalogUniverse(
	request EditionRequest,
	candidates []Edition,
) CatalogUniverseIdentity {
	result := CatalogUniverseIdentity{
		Status: "unresolved",
	}

	series := normalizeEditionTitle(request.Series)
	number := normalizeEditionNumber(request.Number)

	if series == "" ||
		number == "" ||
		request.Year == nil ||
		*request.Year < 1800 ||
		*request.Year > 2199 {
		result.Status = "insufficient_identity"
		return result
	}

	if len(candidates) >= 200 {
		result.Status = "candidate_limit"
		return result
	}

	expectedPublisher := normalizePublisher(
		request.Publisher,
	)

	matches := make(map[int64]Edition)

	for _, candidate := range candidates {
		if candidate.ID <= 0 ||
			candidate.VariantOfID != nil ||
			normalizeEditionTitle(candidate.Series) != series ||
			normalizeEditionNumber(candidate.Number) != number ||
			editionYear(candidate.Date) != *request.Year {
			continue
		}

		publisher := normalizePublisher(
			candidate.Publisher,
		)

		if publisher == "" {
			result.Status = "insufficient_identity"
			return result
		}

		if expectedPublisher != "" &&
			publisher != expectedPublisher {
			continue
		}

		// Retain potentially conflicting collected
		// editions until uniqueness has been established.
		matches[candidate.ID] = candidate
	}

	if len(matches) == 0 {
		result.Status = "missing"
		return result
	}

	if len(matches) != 1 {
		result.Status = "ambiguous"
		return result
	}

	for _, candidate := range matches {
		format := normalizeText(candidate.Format)

		if format == "collected edition" ||
			strings.Contains(format, "omnibus") ||
			strings.Contains(series, "omnibus") {
			result.Status = "collected_edition"
			return result
		}

		suggestions := database.ClassifyComicUniverse(
			database.UniverseClassificationInput{
				Series: candidate.Series,
				Publisher: normalizePublisher(
					candidate.Publisher,
				),
			},
		)

		if len(suggestions) == 0 {
			result.Status = "unsupported_universe"
			return result
		}

		for index := range suggestions {
			suggestions[index].Evidence =
				"offline_catalog_identity"
		}

		result.Status = "matched"
		result.EditionID = candidate.ID
		result.Publisher = candidate.Publisher
		result.Suggestions = suggestions
	}

	return result
}

// ResolveCatalogUniverse retrieves standalone edition
// candidates from the existing read-only offline catalog.
//
// Catalog lookups remain separate from metadata persistence.
// This function never changes the user's library.
func (p *Provider) ResolveCatalogUniverse(
	ctx context.Context,
	request EditionRequest,
) (CatalogUniverseIdentity, error) {
	if err := ctx.Err(); err != nil {
		return CatalogUniverseIdentity{}, err
	}

	if strings.TrimSpace(request.Series) == "" ||
		len(request.Series) > 1000 ||
		normalizeEditionNumber(request.Number) == "" ||
		request.Year == nil {
		return CatalogUniverseIdentity{
			Status: "insufficient_identity",
		}, nil
	}

	candidates, err := p.FindEditions(
		ctx, request.Series, 200,
	)

	if err != nil {
		return CatalogUniverseIdentity{}, err
	}

	if err := ctx.Err(); err != nil {
		return CatalogUniverseIdentity{}, err
	}

	return resolveCatalogUniverse(
		request, candidates,
	), nil
}
