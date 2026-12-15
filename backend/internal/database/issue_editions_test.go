package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestIssueSegmentEvidenceAndReplacement(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "mapping.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	_, err = db.Exec(`INSERT INTO issue_identities(id,reference_json) VALUES('one','{}'),('two','{}'); INSERT INTO books(id,title,path,relative_path,format,size,modified,page_count,library_id) VALUES('book','Synthetic omnibus','fixture.cbz','fixture.cbz','cbz',500,10,100,'default');`)
	if err != nil {
		t.Fatal(err)
	}
	start, end, cover := 10, 25, 8
	e := IssueEdition{BookID: "book", Segment: 1, PageStart: &start, PageEnd: &end, CoverPage: &cover, IdentityEvidence: "manual", Modified: 10, Size: 500}
	if err = SaveIssueSegment(ctx, db, "one", e); err != nil {
		t.Fatal(err)
	}
	editions, err := GetIssueEditions(ctx, db, "one")
	if err != nil || len(editions) != 1 {
		t.Fatal(editions, err)
	}
	if *editions[0].CoverPage != 8 || editions[0].EndEvidence != "manual" {
		t.Fatal("cover and boundary evidence conflated")
	}
	if err = SaveIssueSegment(ctx, db, "two", e); err != ErrJourneyInput {
		t.Fatal("overlap accepted", err)
	}
	e.SharedPages = true
	if err = SaveIssueSegment(ctx, db, "two", e); err != nil {
		t.Fatal(err)
	}
	invalid := 101
	e.PageEnd = &invalid
	if err = SaveIssueSegment(ctx, db, "one", e); err != ErrJourneyInput {
		t.Fatal("out-of-range mapping accepted", err)
	}
	e.PageEnd = &end
	e.Modified = 11
	if err = SaveIssueSegment(ctx, db, "one", e); err != ErrJourneyInput {
		t.Fatal("stale write accepted", err)
	}
	_, err = db.Exec(`UPDATE books SET modified=11 WHERE id='book'`)
	if err != nil {
		t.Fatal(err)
	}
	editions, err = GetIssueEditions(ctx, db, "one")
	if err != nil || editions[0].Status != "stale" {
		t.Fatal("stale boundary playable", err)
	}
	// Independent cover evidence is useful even before the issue start is known.
	e.Modified = 11
	e.PageStart = nil
	e.PageEnd = nil
	e.SharedPages = false
	if err = SaveIssueSegment(ctx, db, "one", e); err != nil {
		t.Fatal(err)
	}
	editions, err = GetIssueEditions(ctx, db, "one")
	if err != nil || editions[0].Status != "unresolved" || editions[0].CoverPage == nil || editions[0].StartEvidence != "" {
		t.Fatal("unknown start turned into verified location", err)
	}
}
