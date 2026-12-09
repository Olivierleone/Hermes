package offline

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// realityIdentityFixture constructs an original issue
// reference and matching canonical catalog identity.
func realityIdentityFixture() (
	database.ComicReference, Edition,
) {
	start := 1963
	publication := 1981

	return database.ComicReference{
		Series:          "The X-Men",
		Number:          "141",
		NumberKind:      "issue",
		Publisher:       "Marvel Comics",
		StartYear:       &start,
		PublicationYear: &publication,
	}, Edition{
		ID:        100,
		SeriesID:  1,
		Series:    "The X-Men",
		Number:    "141",
		Publisher: "Marvel",
		StartYear: &start,
		Date:      "1981-01-01",
		Format:    "comic book",
	}
}

func TestRealityIdentityExactMatch(t *testing.T) {
	reference, candidate := realityIdentityFixture()

	id, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if id != 100 || status != "matched" {
		t.Fatalf("unexpected match: %d %s", id, status)
	}
}

func TestRealityIdentityLeadingArticle(t *testing.T) {
	reference, candidate := realityIdentityFixture()
	candidate.Series = "X-Men"

	id, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if id != 100 || status != "matched" {
		t.Fatalf("article normalization failed: %d %s", id, status)
	}
}

func TestRealityIdentityWrongRun(t *testing.T) {
	reference, candidate := realityIdentityFixture()

	year := 2011
	candidate.StartYear = &year

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "missing" {
		t.Fatal("incorrect run accepted")
	}
}

func TestRealityIdentityWrongPublicationYear(t *testing.T) {
	reference, candidate := realityIdentityFixture()
	candidate.Date = "1982-01-01"

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "missing" {
		t.Fatal("incorrect publication year accepted")
	}
}

func TestRealityIdentityWrongPublisher(t *testing.T) {
	reference, candidate := realityIdentityFixture()
	candidate.Publisher = "DC Comics"

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "missing" {
		t.Fatal("incorrect publisher accepted")
	}
}

func TestRealityIdentityWrongNumber(t *testing.T) {
	reference, candidate := realityIdentityFixture()
	candidate.Number = "142"

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "missing" {
		t.Fatal("incorrect issue number accepted")
	}
}

func TestRealityIdentityAmbiguous(t *testing.T) {
	reference, candidate := realityIdentityFixture()

	second := candidate
	second.ID = 101

	_, status := resolveRealityEdition(
		reference, []Edition{candidate, second},
	)

	if status != "ambiguous" {
		t.Fatal("ambiguous identity accepted")
	}
}

func TestRealityIdentityVariantRejected(t *testing.T) {
	reference, candidate := realityIdentityFixture()

	original := int64(99)
	candidate.VariantOfID = &original

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "missing" {
		t.Fatal("variant accepted as canonical issue")
	}
}

func TestRealityIdentityMissingRun(t *testing.T) {
	reference, candidate := realityIdentityFixture()
	reference.StartYear = nil

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "insufficient_identity" {
		t.Fatal("missing run identity accepted")
	}
}

func TestRealityIdentityCollectedEdition(t *testing.T) {
	reference, candidate := realityIdentityFixture()
	candidate.Format = "collected edition"

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "collected_edition" {
		t.Fatal("collection accepted as original issue")
	}
}

func TestRealityIdentityAnnualNotGuessed(t *testing.T) {
	reference, candidate := realityIdentityFixture()
	reference.NumberKind = "annual"

	_, status := resolveRealityEdition(
		reference, []Edition{candidate},
	)

	if status != "insufficient_identity" {
		t.Fatal("annual identity guessed")
	}
}

func TestRealityIdentityCandidateLimit(t *testing.T) {
	reference, candidate := realityIdentityFixture()

	candidates := make([]Edition, 200)

	for index := range candidates {
		candidates[index] = candidate
	}

	_, status := resolveRealityEdition(
		reference, candidates,
	)

	if status != "candidate_limit" {
		t.Fatal("truncated candidate set accepted")
	}
}

// realityMembershipFixture creates an isolated offline
// catalog with two documented issue memberships.
func realityMembershipFixture(t *testing.T) *Provider {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		filepath.Join(t.TempDir(), "reality-identity.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		db.Close()
	})

	_, err = db.Exec(`
CREATE TABLE metadata_info (
    key TEXT PRIMARY KEY,
    value TEXT
);

CREATE TABLE reality_catalog (
    id INTEGER PRIMARY KEY,
    franchise TEXT,
    name TEXT,
    designation TEXT,
    publication_year INTEGER,
    publication_year_uncertain INTEGER
);

CREATE TABLE reality_issues (
    reality_id INTEGER,
    issue_id INTEGER,
    PRIMARY KEY(reality_id, issue_id)
);

CREATE TABLE publishers (
    id INTEGER PRIMARY KEY,
    name TEXT
);

CREATE TABLE series (
    id INTEGER PRIMARY KEY,
    name TEXT,
    publisher_id INTEGER,
    year_began INTEGER,
    year_began_uncertain INTEGER,
    language_id INTEGER,
    publishing_format TEXT
);

CREATE TABLE issues (
    id INTEGER PRIMARY KEY,
    series_id INTEGER,
    number TEXT,
    title TEXT,
    key_date TEXT,
    valid_isbn TEXT,
    variant_of_id INTEGER
);

INSERT INTO metadata_info
VALUES ('reality_catalog_version', '1');

INSERT INTO publishers VALUES (1, 'Marvel');

INSERT INTO series VALUES (
    1, 'The X-Men', 1, 1963, 0, 25, 'comic book'
);

INSERT INTO issues VALUES (
    100, 1, '141', 'Fixture story', '1981-01-01',
    '', NULL
);

INSERT INTO reality_catalog VALUES
    (1, 'marvel', 'Main reality', 'Earth-616', 1961, 0),
    (2, 'marvel', 'Alternate reality', 'Earth-811', 1981, 0);

INSERT INTO reality_issues VALUES
    (1, 100),
    (2, 100);
`)

	if err != nil {
		t.Fatal(err)
	}

	return &Provider{
		db:       db,
		Snapshot: "fixture",
	}
}

func TestRealityIdentityDatabaseMemberships(t *testing.T) {
	provider := realityMembershipFixture(t)

	reference, _ := realityIdentityFixture()

	result, err := provider.ResolveIssueRealities(
		context.Background(), reference,
	)

	if err != nil ||
		result.Status != "matched" ||
		result.IssueID != 100 ||
		len(result.Realities) != 2 {
		t.Fatalf("unexpected memberships: %+v, %v", result, err)
	}
}

func TestRealityIdentityDatabaseMissingMemberships(t *testing.T) {
	provider := realityMembershipFixture(t)

	if _, err := provider.db.Exec(
		"DELETE FROM reality_issues",
	); err != nil {
		t.Fatal(err)
	}

	reference, _ := realityIdentityFixture()

	result, err := provider.ResolveIssueRealities(
		context.Background(), reference,
	)

	if err != nil ||
		result.Status != "no_documented_realities" ||
		len(result.Realities) != 0 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestRealityIdentityDatabaseAmbiguity(t *testing.T) {
	provider := realityMembershipFixture(t)

	_, err := provider.db.Exec(`
INSERT INTO issues VALUES (
    101, 1, '141', 'Another issue',
    '1981-01-01', '', NULL
)
`)

	if err != nil {
		t.Fatal(err)
	}

	reference, _ := realityIdentityFixture()

	result, err := provider.ResolveIssueRealities(
		context.Background(), reference,
	)

	if err != nil ||
		result.Status != "ambiguous" ||
		len(result.Realities) != 0 {
		t.Fatalf("ambiguous membership accepted: %+v, %v", result, err)
	}
}

func TestRealityIdentityCancellation(t *testing.T) {
	provider := realityMembershipFixture(t)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	reference, _ := realityIdentityFixture()

	_, err := provider.ResolveIssueRealities(
		ctx, reference,
	)

	if err == nil {
		t.Fatal("cancelled lookup continued")
	}
}
