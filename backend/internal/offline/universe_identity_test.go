package offline

import (
	"testing"
)

// universeIdentityFixture constructs an exact synthetic
// catalog issue identity and corresponding local metadata.
func universeIdentityFixture() (
	EditionRequest, Edition,
) {
	year := 1981

	return EditionRequest{
		Series: "The X-Men",
		Number: "141",
		Year:   &year,
	}, Edition{
		ID:        1,
		Series:    "The X-Men",
		Publisher: "Marvel Comics",
		Number:    "141",
		Date:      "1981-01-01",
		Format:    "comic book",
	}
}

func TestCatalogUniverseMarvelIdentity(t *testing.T) {
	request, candidate := universeIdentityFixture()

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "matched" ||
		result.EditionID != candidate.ID ||
		len(result.Suggestions) != 1 ||
		result.Suggestions[0].UniverseID != "marvel" ||
		result.Suggestions[0].Evidence !=
			"offline_catalog_identity" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCatalogUniverseDCIdentity(t *testing.T) {
	request, candidate := universeIdentityFixture()

	request.Series = "Batman"
	candidate.Series = "Batman"
	candidate.Publisher = "DC Comics"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "matched" ||
		len(result.Suggestions) != 1 ||
		result.Suggestions[0].UniverseID != "dc" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCatalogUniverseFranchisePriority(t *testing.T) {
	request, candidate := universeIdentityFixture()

	request.Series = "Star Wars"
	candidate.Series = "Star Wars"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "matched" ||
		len(result.Suggestions) != 1 ||
		result.Suggestions[0].UniverseID != "star-wars" {
		t.Fatalf("licensed property misclassified: %+v", result)
	}
}

func TestCatalogUniverseMissingYear(t *testing.T) {
	request, candidate := universeIdentityFixture()
	request.Year = nil

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "insufficient_identity" {
		t.Fatalf("missing year accepted: %+v", result)
	}
}

func TestCatalogUniverseWrongYear(t *testing.T) {
	request, candidate := universeIdentityFixture()
	candidate.Date = "2011-01-01"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "missing" {
		t.Fatalf("incorrect year accepted: %+v", result)
	}
}

func TestCatalogUniverseWrongNumber(t *testing.T) {
	request, candidate := universeIdentityFixture()
	candidate.Number = "142"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "missing" {
		t.Fatalf("incorrect number accepted: %+v", result)
	}
}

func TestCatalogUniverseWrongSeries(t *testing.T) {
	request, candidate := universeIdentityFixture()
	candidate.Series = "The New Mutants"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "missing" {
		t.Fatalf("incorrect series accepted: %+v", result)
	}
}

func TestCatalogUniverseMultipleEditions(t *testing.T) {
	request, candidate := universeIdentityFixture()

	second := candidate
	second.ID = 2

	result := resolveCatalogUniverse(
		request, []Edition{candidate, second},
	)

	if result.Status != "ambiguous" {
		t.Fatalf("multiple editions accepted: %+v", result)
	}
}

func TestCatalogUniverseMultiplePublishers(t *testing.T) {
	request, candidate := universeIdentityFixture()

	second := candidate
	second.ID = 2
	second.Publisher = "DC Comics"

	result := resolveCatalogUniverse(
		request, []Edition{candidate, second},
	)

	if result.Status != "ambiguous" {
		t.Fatalf("publisher conflict accepted: %+v", result)
	}
}

func TestCatalogUniverseExistingPublisherProtected(t *testing.T) {
	request, candidate := universeIdentityFixture()

	request.Publisher = "DC Comics"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "missing" {
		t.Fatalf("existing publisher conflict ignored: %+v", result)
	}
}

func TestCatalogUniverseCollectedEditionRejected(t *testing.T) {
	request, candidate := universeIdentityFixture()

	candidate.Format = "collected edition"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "collected_edition" {
		t.Fatalf("collected edition accepted: %+v", result)
	}
}

func TestCatalogUniverseCandidateLimit(t *testing.T) {
	request, candidate := universeIdentityFixture()

	candidates := make([]Edition, 200)

	for index := range candidates {
		candidates[index] = candidate
	}

	result := resolveCatalogUniverse(
		request, candidates,
	)

	if result.Status != "candidate_limit" {
		t.Fatalf("truncated candidates accepted: %+v", result)
	}
}

func TestCatalogUniverseUnknownPublisher(t *testing.T) {
	request, candidate := universeIdentityFixture()

	candidate.Publisher = "Unknown Press"

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "unsupported_universe" {
		t.Fatalf("unknown universe guessed: %+v", result)
	}
}

func TestCatalogUniverseMissingIssueNumber(t *testing.T) {
	request, candidate := universeIdentityFixture()

	request.Number = ""

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "insufficient_identity" {
		t.Fatalf("incomplete identity accepted: %+v", result)
	}
}

func TestCatalogUniverseEmptyPublisher(t *testing.T) {
	request, candidate := universeIdentityFixture()

	candidate.Publisher = ""

	result := resolveCatalogUniverse(
		request, []Edition{candidate},
	)

	if result.Status != "insufficient_identity" {
		t.Fatalf("empty publisher accepted: %+v", result)
	}
}
