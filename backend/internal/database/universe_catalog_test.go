package database

import "testing"

// catalogClassificationFixture describes a synthetic
// offline catalog match for storage validation.
func catalogClassificationFixture() CatalogClassification {
	return CatalogClassification{
		BookID:           "book-1",
		SourceModified:   100,
		SourceSize:       5000,
		Series:           "The X-Men",
		Number:           "141",
		PublicationYear:  1981,
		CatalogPublisher: "Marvel Comics",
		CatalogEditionID: 1234,
		CatalogSnapshot:  "fixture",
	}
}

func TestCatalogClassificationValidIdentity(t *testing.T) {
	input := catalogClassificationFixture()

	if err := validateCatalogClassification(input); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogClassificationMissingEdition(t *testing.T) {
	input := catalogClassificationFixture()
	input.CatalogEditionID = 0

	if validateCatalogClassification(input) == nil {
		t.Fatal("missing catalog edition accepted")
	}
}

func TestCatalogClassificationMissingYear(t *testing.T) {
	input := catalogClassificationFixture()
	input.PublicationYear = 0

	if validateCatalogClassification(input) == nil {
		t.Fatal("missing publication year accepted")
	}
}

func TestCatalogClassificationMissingSnapshot(t *testing.T) {
	input := catalogClassificationFixture()
	input.CatalogSnapshot = ""

	if validateCatalogClassification(input) == nil {
		t.Fatal("missing catalog provenance accepted")
	}
}

func TestCatalogClassificationPublisherConflict(t *testing.T) {
	input := catalogClassificationFixture()
	input.OriginalPublisher = "DC Comics"

	if validateCatalogClassification(input) == nil {
		t.Fatal("conflicting publisher accepted")
	}
}

func TestCatalogClassificationPublisherAlias(t *testing.T) {
	input := catalogClassificationFixture()
	input.OriginalPublisher = "Marvel"

	if err := validateCatalogClassification(input); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogClassificationMarvel(t *testing.T) {
	result := catalogPublisherSuggestions(
		"The X-Men", "Marvel Comics",
	)

	if len(result) != 1 ||
		result[0].UniverseID != "marvel" ||
		result[0].Evidence != "offline_catalog_identity" {
		t.Fatalf("unexpected classification: %+v", result)
	}
}

func TestCatalogClassificationLicensedFranchise(t *testing.T) {
	result := catalogPublisherSuggestions(
		"Star Wars: Darth Vader", "Marvel Comics",
	)

	if len(result) != 1 ||
		result[0].UniverseID != "star-wars" {
		t.Fatalf("franchise priority lost: %+v", result)
	}
}

func TestCatalogClassificationUnknownUniverse(t *testing.T) {
	result := catalogPublisherSuggestions(
		"Unknown Comic", "Unknown Publisher",
	)

	if len(result) != 0 {
		t.Fatal("unknown classification guessed")
	}
}
