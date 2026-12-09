package database

import (
	"encoding/json"
	"testing"
)

// classificationIssue constructs synthetic original issue
// identities for collected classification tests.
func classificationIssue(
	series, publisher string,
) ComicReference {
	year := 1963

	return ComicReference{
		Series:     series,
		Number:     "1",
		NumberKind: "issue",
		Publisher:  publisher,
		StartYear:  &year,
	}
}

func TestCollectedUniverseMarvelConsensus(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("The X-Men", "Marvel Comics"),
			classificationIssue("Fantastic Four", "Marvel"),
		},
		"",
	)

	if len(result) != 1 ||
		result[0].UniverseID != "marvel" ||
		result[0].Evidence != "collected_issue_consensus" {
		t.Fatalf("unexpected suggestions: %+v", result)
	}
}

func TestCollectedUniverseDCConsensus(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("Batman", "DC Comics"),
			classificationIssue("Detective Comics", "DC"),
		},
		"",
	)

	if len(result) != 1 ||
		result[0].UniverseID != "dc" {
		t.Fatalf("unexpected suggestions: %+v", result)
	}
}

func TestCollectedUniverseLicensedProperty(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("Star Wars", "Marvel"),
			classificationIssue("Star Wars: Darth Vader", "Marvel"),
		},
		"",
	)

	if len(result) != 1 ||
		result[0].UniverseID != "star-wars" {
		t.Fatalf("licensed franchise misclassified: %+v", result)
	}
}

func TestCollectedUniverseMixedFranchises(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("Star Wars", "Marvel"),
			classificationIssue("Fantastic Four", "Marvel"),
		},
		"",
	)

	if len(result) != 0 {
		t.Fatalf("mixed collection accepted: %+v", result)
	}
}

func TestCollectedUniverseMixedPublishers(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("Batman", "DC"),
			classificationIssue("Fantastic Four", "Marvel"),
		},
		"",
	)

	if len(result) != 0 {
		t.Fatalf("mixed publishers accepted: %+v", result)
	}
}

func TestCollectedUniverseParentConflict(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("The X-Men", "Marvel"),
		},
		"DC Comics",
	)

	if len(result) != 0 {
		t.Fatal("conflicting parent publisher accepted")
	}
}

func TestCollectedUniverseMissingIdentity(t *testing.T) {
	issue := classificationIssue("The X-Men", "Marvel")
	issue.StartYear = nil

	result := classifyCollectedContents(
		[]ComicReference{issue}, "",
	)

	if len(result) != 0 {
		t.Fatal("incomplete identity accepted")
	}
}

func TestCollectedUniverseUnknownPublisher(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("Unknown Comic", "Unknown"),
		},
		"",
	)

	if len(result) != 0 {
		t.Fatal("unknown universe guessed")
	}
}

func TestCollectedUniverseMissingPublisher(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("The X-Men", "Marvel"),
			classificationIssue("Fantastic Four", ""),
		},
		"",
	)

	if len(result) != 0 {
		t.Fatal("incomplete publisher consensus accepted")
	}
}

func TestCollectedUniverseCrossoverConsensus(t *testing.T) {
	result := classifyCollectedContents(
		[]ComicReference{
			classificationIssue("Transformers / G.I. Joe", "IDW"),
			classificationIssue("Transformers vs G.I. Joe", "IDW"),
		},
		"",
	)

	if len(result) != 2 ||
		result[0].UniverseID != "gi-joe" ||
		result[1].UniverseID != "transformers" {
		t.Fatalf("unexpected crossover: %+v", result)
	}
}

func TestCollectedUniverseEmptyContents(t *testing.T) {
	result := classifyCollectedContents(nil, "Marvel")

	if len(result) != 0 {
		t.Fatal("empty collection classified")
	}
}

func TestCollectedUniverseDatabaseEvidence(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	references := []ComicReference{
		classificationIssue("The X-Men", "Marvel Comics"),
		classificationIssue("Fantastic Four", "Marvel"),
	}

	for index, reference := range references {
		encoded, err := json.Marshal(reference)

		if err != nil {
			t.Fatal(err)
		}

		_, err = db.Exec(`
UPDATE collected_edition_issues
SET reference_json = ?
WHERE book_id = ?
  AND position = ?
`, string(encoded), snapshot.BookID, index+1)

		if err != nil {
			t.Fatal(err)
		}
	}

	result, err := collectedUniverseSuggestions(
		db, snapshot.BookID, "",
	)

	if err != nil ||
		len(result) != 1 ||
		result[0].UniverseID != "marvel" {
		t.Fatalf("unexpected database evidence: %+v, %v", result, err)
	}
}

func TestCollectedUniverseDatabaseStaleEvidence(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	_, err := db.Exec(`
UPDATE books
SET modified = modified + 1
WHERE id = ?
`, snapshot.BookID)

	if err != nil {
		t.Fatal(err)
	}

	result, err := collectedUniverseSuggestions(
		db, snapshot.BookID, "",
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("stale evidence accepted: %+v, %v", result, err)
	}
}

func TestCollectedUniverseDatabaseMangaExcluded(t *testing.T) {
	db, snapshot := issueLocationFixture(t)

	_, err := db.Exec(`
UPDATE libraries
SET type = 'manga'
`)

	if err != nil {
		t.Fatal(err)
	}

	result, err := collectedUniverseSuggestions(
		db, snapshot.BookID, "",
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("manga evidence accepted: %+v, %v", result, err)
	}
}
