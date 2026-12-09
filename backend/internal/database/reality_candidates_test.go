package database

import "testing"

// realityDiscoveryFixture creates a complete original
// issue identity for discovery and deduplication tests.
func realityDiscoveryFixture() ComicMatchCandidate {
	start := 1963
	publication := 1981

	return ComicMatchCandidate{
		BookID:          "standalone",
		Series:          "The X-Men",
		Number:          "141",
		Publisher:       "Marvel Comics",
		NumberKind:      "issue",
		StartYear:       &start,
		PublicationYear: &publication,
	}
}

func TestRealityDiscoveryStandalone(t *testing.T) {
	candidate := realityDiscoveryFixture()

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{candidate}, nil,
	)

	if len(result) != 1 ||
		result[0].Reference.Number != "141" ||
		result[0].Key == "" {
		t.Fatalf("unexpected candidates: %+v", result)
	}
}

func TestRealityDiscoveryCollectedOnly(t *testing.T) {
	candidate := realityDiscoveryFixture()
	candidate.BookID = "omnibus"

	result := mergeRealityDiscoveryCandidates(
		nil,
		collectedMatchIndex{
			"fixture": []ComicMatchCandidate{candidate},
		},
	)

	if len(result) != 1 {
		t.Fatalf("collected issue missing: %+v", result)
	}
}

func TestRealityDiscoveryDeduplicatesOwnership(t *testing.T) {
	direct := realityDiscoveryFixture()

	contained := direct
	contained.BookID = "omnibus"
	contained.Number = "0141"
	contained.Publisher = "Marvel"

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{direct},
		collectedMatchIndex{
			"fixture": []ComicMatchCandidate{contained},
		},
	)

	if len(result) != 1 ||
		result[0].Reference.Number != "141" {
		t.Fatalf("duplicate identity retained: %+v", result)
	}
}

func TestRealityDiscoveryPreservesDifferentRuns(t *testing.T) {
	first := realityDiscoveryFixture()

	second := first
	second.BookID = "another-run"

	start := 2011
	publication := 2012

	second.StartYear = &start
	second.PublicationYear = &publication

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{first, second}, nil,
	)

	if len(result) != 2 {
		t.Fatalf("distinct runs merged: %+v", result)
	}
}

func TestRealityDiscoveryMissingRun(t *testing.T) {
	candidate := realityDiscoveryFixture()
	candidate.StartYear = nil

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{candidate}, nil,
	)

	if len(result) != 0 {
		t.Fatal("incomplete run accepted")
	}
}

func TestRealityDiscoveryMissingPublisher(t *testing.T) {
	candidate := realityDiscoveryFixture()
	candidate.Publisher = ""

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{candidate}, nil,
	)

	if len(result) != 0 {
		t.Fatal("unknown publisher accepted")
	}
}

func TestRealityDiscoveryMissingPublicationYear(t *testing.T) {
	candidate := realityDiscoveryFixture()
	candidate.PublicationYear = nil

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{candidate}, nil,
	)

	if len(result) != 0 {
		t.Fatal("unknown publication year accepted")
	}
}

func TestRealityDiscoveryRejectsCollectionTitle(t *testing.T) {
	candidate := realityDiscoveryFixture()
	candidate.Series = "X-Men Omnibus"

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{candidate}, nil,
	)

	if len(result) != 0 {
		t.Fatal("collection treated as original issue")
	}
}

func TestRealityDiscoveryRejectsAnnual(t *testing.T) {
	candidate := realityDiscoveryFixture()
	candidate.NumberKind = "annual"

	result := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{candidate}, nil,
	)

	if len(result) != 0 {
		t.Fatal("unsupported annual accepted")
	}
}

func TestRealityDiscoveryStableOrdering(t *testing.T) {
	first := realityDiscoveryFixture()

	second := first
	second.Number = "142"

	forward := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{first, second}, nil,
	)

	reverse := mergeRealityDiscoveryCandidates(
		[]ComicMatchCandidate{second, first}, nil,
	)

	if len(forward) != 2 ||
		len(reverse) != 2 ||
		forward[0].Key != reverse[0].Key ||
		forward[1].Key != reverse[1].Key {
		t.Fatal("unstable candidate ordering")
	}
}
