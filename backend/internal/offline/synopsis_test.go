package offline

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// newSynopsisFixture constructs an isolated synthetic
// snapshot without accessing personal comic databases.
func newSynopsisFixture(t *testing.T) *SynopsisProvider {
	t.Helper()

	path := filepath.Join(t.TempDir(), "synopsis.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
CREATE TABLE source_info (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

INSERT INTO source_info VALUES
    ('schema_version', '1'),
    ('source', 'Marvel Database');

CREATE TABLE issue_synopses (
    page_id INTEGER PRIMARY KEY,
    revision_id INTEGER,
    article_title TEXT,
    series TEXT,
    series_key TEXT,
    wiki_volume INTEGER,
    issue_number TEXT,
    number_key TEXT,
    publication_year INTEGER,
    release_date TEXT,
    source_url TEXT
);

CREATE TABLE story_sections (
    page_id INTEGER,
    story_number INTEGER,
    story_title TEXT,
    synopsis TEXT,
    PRIMARY KEY (page_id, story_number)
);

INSERT INTO issue_synopses VALUES
    (1, 100, 'Example Vol 1 141', 'Example',
     'example', 1, '141', '141', 1981,
     'October 21, 1980', 'https://example.com/1'),

    (2, 200, 'Example Vol 2 141', 'Example',
     'example', 2, '141', '141', 2015,
     'January 1, 2015', 'https://example.com/2'),

    (3, 300, 'Duplicate Vol 1 1', 'Duplicate',
     'duplicate', 1, '1', '1', 2024, '', ''),

    (4, 400, 'Duplicate Vol 2 1', 'Duplicate',
     'duplicate', 2, '1', '1', 2024, '', '');

INSERT INTO story_sections VALUES
    (1, 1, 'Original story', 'Synthetic original synopsis.'),
    (1, 2, 'Epilogue', 'Synthetic second story.'),
    (2, 1, 'Later story', 'Synthetic later synopsis.'),
    (3, 1, 'First', 'Synthetic ambiguous synopsis.'),
    (4, 1, 'Second', 'Synthetic ambiguous synopsis.');
`)

	closeErr := db.Close()

	if err != nil {
		t.Fatal(err)
	}

	if closeErr != nil {
		t.Fatal(closeErr)
	}

	provider, err := OpenSynopsis(path)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		provider.Close()
	})

	return provider
}

func TestSynopsisOriginalIssue(t *testing.T) {
	provider := newSynopsisFixture(t)

	result, err := provider.LookupIssue(
		context.Background(),
		"Marvel Comics",
		"The Example",
		"#0141",
		1981,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Status != "candidate" ||
		result.Issue == nil ||
		result.Issue.PageID != 1 ||
		len(result.Issue.Stories) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}

	if result.Issue.PublicationYear != 1981 ||
		result.Issue.ReleaseDate != "October 21, 1980" {
		t.Fatal("publication and release dates must remain distinct")
	}
}

func TestSynopsisDifferentComicRuns(t *testing.T) {
	provider := newSynopsisFixture(t)

	result, err := provider.LookupIssue(
		context.Background(),
		"Marvel",
		"Example",
		"141",
		2015,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Issue == nil || result.Issue.PageID != 2 {
		t.Fatalf("incorrect comic run: %+v", result)
	}
}

func TestSynopsisRejectsAmbiguousIssue(t *testing.T) {
	provider := newSynopsisFixture(t)

	result, err := provider.LookupIssue(
		context.Background(),
		"Marvel",
		"Duplicate",
		"1",
		2024,
	)

	if err != nil || result.Status != "ambiguous" ||
		result.Issue != nil {
		t.Fatalf("expected ambiguity: %+v, %v", result, err)
	}
}

func TestSynopsisRejectsMissingYear(t *testing.T) {
	provider := newSynopsisFixture(t)

	result, err := provider.LookupIssue(
		context.Background(),
		"Marvel",
		"Example",
		"141",
		0,
	)

	if err != nil || result.Status != "insufficient_identity" {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestSynopsisMissingIssue(t *testing.T) {
	provider := newSynopsisFixture(t)

	result, err := provider.LookupIssue(
		context.Background(),
		"Marvel",
		"Example",
		"999",
		1981,
	)

	if err != nil || result.Status != "missing" {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestSynopsisPublisherIsolation(t *testing.T) {
	provider := newSynopsisFixture(t)

	result, err := provider.LookupIssue(
		context.Background(),
		"DC Comics",
		"Example",
		"141",
		1981,
	)

	if err != nil || result.Status != "unsupported" {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestSynopsisDatabaseReadOnly(t *testing.T) {
	provider := newSynopsisFixture(t)

	if _, err := provider.db.Exec(
		"DELETE FROM story_sections",
	); err == nil {
		t.Fatal("synopsis database accepted a write")
	}
}

func TestSynopsisMissingDatabase(t *testing.T) {
	provider, err := OpenSynopsis(
		filepath.Join(t.TempDir(), "missing.db"),
	)

	if provider != nil {
		provider.Close()
		t.Fatal("opened a missing database")
	}

	if err == nil {
		t.Fatal("expected missing database error")
	}
}

func TestSynopsisCancelledLookup(t *testing.T) {
	provider := newSynopsisFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := provider.LookupIssue(
		ctx, "Marvel", "Example", "141", 1981,
	)

	if err == nil {
		t.Fatal("expected cancelled lookup")
	}
}
