package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestIndependentIssueCoverOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "covers.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()

	ctx := context.Background()
	const modified int64 = 1780402234027411174

	_, err = db.Exec(`
        INSERT INTO issue_identities(id,reference_json)
        VALUES('one','{}'),('two','{}');

        INSERT INTO books(
            id,title,path,relative_path,format,
            size,modified,page_count,library_id
        ) VALUES(
            'book','Synthetic omnibus','fixture.cbz',
            'fixture.cbz','cbz',500,1780402234027411174,
            899,'default'
        );
    `)
	if err != nil {
		t.Fatal(err)
	}

	start, end, original := 5, 49, 4

	mapping := IssueEdition{
		BookID:           "book",
		Segment:          39,
		PageStart:        &start,
		PageEnd:          &end,
		CoverPage:        &original,
		IdentityEvidence: "manual",
		Modified:         modified,
		Size:             500,
	}

	if err := SaveIssueSegment(ctx, db, "one", mapping); err != nil {
		t.Fatal(err)
	}

	// Simulate existing non-manual boundary evidence.
	_, err = db.Exec(`
        UPDATE issue_edition_segments
        SET start_evidence='existing_verified_location',
            end_evidence='inferred'
        WHERE issue_id='one'
    `)
	if err != nil {
		t.Fatal(err)
	}

	cover := IssueCoverPageOverride{
		BookID:    "book",
		Segment:   39,
		CoverPage: 6,
		Modified:  modified,
		Size:      500,
	}

	if err := SaveIssueCoverPage(ctx, db, "one", cover); err != nil {
		t.Fatal(err)
	}

	verify := func() {
		t.Helper()

		editions, err := GetIssueEditions(ctx, db, "one")
		if err != nil || len(editions) != 1 {
			t.Fatal(editions, err)
		}

		e := editions[0]

		if e.CoverPage == nil || *e.CoverPage != 6 ||
			e.CoverEvidence != "manual" {
			t.Fatal("manual cover not applied")
		}

		if e.PageStart == nil || *e.PageStart != 5 ||
			e.PageEnd == nil || *e.PageEnd != 49 ||
			e.StartEvidence != "existing_verified_location" ||
			e.EndEvidence != "inferred" ||
			e.IdentityEvidence != "manual" ||
			e.Status != "verified" {
			t.Fatal("reading mapping changed")
		}
	}

	verify()

	invalid := cover
	invalid.CoverPage = 900
	if err := SaveIssueCoverPage(ctx, db, "one", invalid); err != ErrJourneyInput {
		t.Fatal("invalid page accepted", err)
	}

	invalid = cover
	invalid.Modified++
	if err := SaveIssueCoverPage(ctx, db, "one", invalid); err != ErrJourneyInput {
		t.Fatal("incorrect fingerprint accepted", err)
	}

	invalid = cover
	invalid.Segment = 38
	if err := SaveIssueCoverPage(ctx, db, "one", invalid); err != ErrJourneyInput {
		t.Fatal("incorrect segment accepted", err)
	}

	if err := SaveIssueCoverPage(ctx, db, "two", cover); err != ErrJourneyInput {
		t.Fatal("unrelated issue accepted", err)
	}

	verify()

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}

	verify()

	var storedCover int
	err = db.QueryRow(`
        SELECT cover_page FROM issue_edition_segments
        WHERE issue_id='one'
    `).Scan(&storedCover)

	if err != nil || storedCover != 4 {
		t.Fatal("original mapping was overwritten", err)
	}
}

func TestCollectedEditionCoverOverride(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "automatic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()

	_, err = db.Exec(`
        INSERT INTO books(
            id,title,path,relative_path,format,
            size,modified,page_count,library_id
        ) VALUES(
            'omnibus','Synthetic omnibus','fixture.cbz',
            'fixture.cbz','cbz',5000,100,200,'default'
        );

        INSERT INTO issue_identities(id,reference_json)
        VALUES(
            'issue-one',
            '{"series":"The X-Men","number":"1","numberKind":"issue","publisher":"Marvel Comics","startYear":1963,"publicationYear":1963}'
        );

        INSERT INTO collected_editions(
            book_id,source,reference,source_modified,source_size
        ) VALUES('omnibus','fixture','fixture',100,5000);

        INSERT INTO collected_edition_issues(
            book_id,position,match_key,reference_json
        ) VALUES(
            'omnibus',1,'issue-1',
            '{"series":"The X-Men","number":"1","numberKind":"issue","publisher":"Marvel Comics","startYear":1963,"publicationYear":1963}'
        );
    `)
	if err != nil {
		t.Fatal(err)
	}

	snapshot := CollectedLocationSnapshot{
		BookID:         "omnibus",
		SourceModified: 100,
		SourceSize:     5000,
		References: []string{
			`{"series":"The X-Men","number":"1","numberKind":"issue","publisher":"Marvel Comics","startYear":1963,"publicationYear":1963}`,
		},
	}

	original := 8

	err = SaveCollectedIssueLocations(
		ctx, db, snapshot,
		[]CollectedIssueLocation{{
			Position:  1,
			PageStart: 8,
			CoverPage: &original,
			Evidence:  "explicit_issue_folder",
		}},
	)
	if err != nil {
		t.Fatal(err)
	}

	before, err := GetIssueEditions(ctx, db, "issue-one")
	if err != nil || len(before) != 1 {
		t.Fatal("automatic edition missing", before, err)
	}

	if before[0].CoverPage == nil ||
		*before[0].CoverPage != 8 {
		t.Fatal("automatic cover missing")
	}

	err = SaveIssueCoverPage(
		ctx, db, "issue-one",
		IssueCoverPageOverride{
			BookID:    "omnibus",
			Segment:   1,
			CoverPage: 6,
			Modified:  100,
			Size:      5000,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	after, err := GetIssueEditions(ctx, db, "issue-one")
	if err != nil || len(after) != 1 {
		t.Fatal(after, err)
	}

	a, b := before[0], after[0]

	if b.CoverPage == nil || *b.CoverPage != 6 ||
		b.CoverEvidence != "manual" {
		t.Fatal("manual cover not applied")
	}

	if a.PageStart == nil || b.PageStart == nil ||
		*a.PageStart != *b.PageStart ||
		a.StartEvidence != b.StartEvidence ||
		a.EndEvidence != b.EndEvidence ||
		a.IdentityEvidence != b.IdentityEvidence ||
		a.Status != b.Status {
		t.Fatal("automatic reading evidence changed")
	}

	var count int
	err = db.QueryRow(`
        SELECT COUNT(*) FROM issue_edition_segments
        WHERE issue_id='issue-one'
    `).Scan(&count)

	if err != nil || count != 0 {
		t.Fatal("unwanted manual mapping created", count, err)
	}

	locations, err := GetCollectedIssueLocations(
		ctx, db, "omnibus",
	)
	if err != nil || len(locations) != 1 ||
		locations[0].CoverPage == nil ||
		*locations[0].CoverPage != 8 {
		t.Fatal("original recognition evidence overwritten")
	}

	// Replacing the archive must invalidate its old cover override.
	_, err = db.Exec(`
        UPDATE books SET modified=101 WHERE id='omnibus'
    `)
	if err != nil {
		t.Fatal(err)
	}

	stale, err := GetIssueEditions(ctx, db, "issue-one")
	if err != nil {
		t.Fatal(err)
	}

	for _, edition := range stale {
		if edition.CoverPage != nil &&
			*edition.CoverPage == 6 {
			t.Fatal("stale cover override exposed")
		}
	}
}
