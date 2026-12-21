package database

import (
	"context"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func TestCollectionPaginationIntegration(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "collection.db"))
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
            'fixture.cbz','cbz',5000,100,2000,'default'
        )
    `)
	if err != nil {
		t.Fatal(err)
	}

	year := 2000

	collection := CollectedEdition{
		BookID:         "omnibus",
		Source:         "fixture",
		Reference:      "pagination-fixture",
		SourceModified: 100,
		SourceSize:     5000,
		Issues:         []CollectedIssue{},
	}

	for number := 120; number >= 1; number-- {
		collection.Issues = append(
			collection.Issues,
			CollectedIssue{
				Comic: ComicReference{
					Series:     "Ultimate Spider-Man",
					Number:     strconv.Itoa(number),
					NumberKind: "issue",
					Publisher:  "Marvel",
					StartYear:  &year,
				},
			},
		)
	}

	if err := SaveCollectedEdition(db, collection); err != nil {
		t.Fatal(err)
	}

	countIdentities := func() int {
		t.Helper()
		var count int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM issue_identities",
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}

	baseline := countIdentities()

	verifyTotal := func(offset, expectedCount, expectedTotal int) {
		t.Helper()

		page, total, err := PrepareCollectionIssuesPage(
			ctx, db, "fixture-user", "omnibus", offset,
		)

		if err != nil {
			t.Fatal(err)
		}

		if page == nil {
			t.Fatal("nil pagination response")
		}

		if len(page) != expectedCount || total != expectedTotal {
			t.Fatalf(
				"offset %d: got count=%d total=%d, want count=%d total=%d",
				offset, len(page), total, expectedCount, expectedTotal,
			)
		}
	}

	load := func(offset int) []JourneyStep {
		t.Helper()

		page, err := PrepareCollectionIssues(
			ctx, db, "fixture-user", "omnibus", offset,
		)
		if err != nil {
			t.Fatal(err)
		}

		if page == nil {
			t.Fatal("nil collection page")
		}

		return page
	}

	verifyPage := func(page []JourneyStep, first, count int) {
		t.Helper()

		if len(page) != count {
			t.Fatalf("got %d issues, want %d", len(page), count)
		}

		for i, step := range page {
			number := first + i

			if step.Comic.Number != strconv.Itoa(number) {
				t.Fatalf("incorrect issue order: %s, want %d",
					step.Comic.Number, number)
			}

			if step.Position != 121-number {
				t.Fatal("original position changed")
			}

			if step.IssueID == "" || step.ID != step.IssueID {
				t.Fatal("invalid issue identity")
			}
		}
	}

	first := load(0)
	verifyPage(first, 1, 48)

	if countIdentities() > baseline+48 {
		t.Fatal("materialized identities outside requested page")
	}

	issueID := first[0].IssueID

	start, end, originalCover := 5, 49, 4

	mapping := IssueEdition{
		BookID:           "omnibus",
		Segment:          120,
		PageStart:        &start,
		PageEnd:          &end,
		CoverPage:        &originalCover,
		IdentityEvidence: "manual",
		Modified:         100,
		Size:             5000,
	}

	if err := SaveIssueSegment(
		ctx, db, issueID, mapping,
	); err != nil {
		t.Fatal(err)
	}

	if err := SaveIssueCoverPage(
		ctx, db, issueID,
		IssueCoverPageOverride{
			BookID:    "omnibus",
			Segment:   120,
			CoverPage: 6,
			Modified:  100,
			Size:      5000,
		},
	); err != nil {
		t.Fatal(err)
	}

	before, err := GetIssueEditions(ctx, db, issueID)
	if err != nil || len(before) == 0 {
		t.Fatal(before, err)
	}

	second := load(48)
	verifyPage(second, 49, 48)

	third := load(96)
	verifyPage(third, 97, 24)

	verifyPage(load(120), 0, 0)
	verifyPage(load(1000), 0, 0)

	verifyTotal(0, 48, 120)
	verifyTotal(48, 48, 120)
	verifyTotal(96, 24, 120)
	verifyTotal(120, 0, 120)
	verifyTotal(1000, 0, 120)

	_, invalidTotal, invalidErr := PrepareCollectionIssuesPage(
		ctx, db, "fixture-user", "omnibus", -1,
	)

	if invalidErr != ErrJourneyInput || invalidTotal != 0 {
		t.Fatal("invalid offset metadata accepted")
	}

	if countIdentities() > baseline+120 {
		t.Fatal("unexpected additional identities")
	}

	seen := map[string]bool{}

	for _, page := range [][]JourneyStep{first, second, third} {
		for _, step := range page {
			if seen[step.IssueID] {
				t.Fatal("duplicate identity across pages")
			}
			seen[step.IssueID] = true
		}
	}

	if len(seen) != 120 {
		t.Fatal("missing collection identities")
	}

	again := load(0)
	verifyPage(again, 1, 48)

	if again[0].IssueID != issueID {
		t.Fatal("issue identity changed after pagination")
	}

	after, err := GetIssueEditions(ctx, db, issueID)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(before, after) {
		t.Fatal("saved edition mappings changed")
	}

	found := false

	for _, edition := range again[0].Editions {
		if edition.BookID != "omnibus" ||
			edition.Segment != 120 {
			continue
		}

		found = true

		if edition.CoverPage == nil ||
			*edition.CoverPage != 6 ||
			edition.CoverEvidence != "manual" ||
			edition.PageStart == nil ||
			*edition.PageStart != 5 ||
			edition.PageEnd == nil ||
			*edition.PageEnd != 49 ||
			edition.Status != "verified" {
			t.Fatal("saved cover or reading boundaries lost")
		}
	}

	if !found {
		t.Fatal("saved edition missing from sorted page")
	}

	var storedCover int

	err = db.QueryRow(`
        SELECT cover_page FROM issue_edition_segments
        WHERE issue_id=? AND book_id='omnibus' AND segment=120
    `, issueID).Scan(&storedCover)

	if err != nil || storedCover != 4 {
		t.Fatal("original cover mapping overwritten", err)
	}

	rows, err := db.Query(`
        SELECT position,json_extract(reference_json,'$.number')
        FROM collected_edition_issues
        WHERE book_id='omnibus'
        ORDER BY position
    `)
	if err != nil {
		t.Fatal(err)
	}

	storedCount := 0

	for rows.Next() {
		var position int
		var number string

		if err := rows.Scan(&position, &number); err != nil {
			rows.Close()
			t.Fatal(err)
		}

		storedCount++

		if position != storedCount ||
			number != strconv.Itoa(121-position) {
			rows.Close()
			t.Fatal("stored catalog order modified")
		}
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatal(err)
	}
	rows.Close()

	if storedCount != 120 {
		t.Fatal("stored collection contents changed")
	}

	_, err = PrepareCollectionIssues(
		ctx, db, "fixture-user", "omnibus", -1,
	)
	if err != ErrJourneyInput {
		t.Fatal("negative offset accepted", err)
	}

	_, err = db.Exec(`
        UPDATE books SET modified=101 WHERE id='omnibus'
    `)
	if err != nil {
		t.Fatal(err)
	}

	verifyPage(load(0), 0, 0)
	verifyTotal(0, 0, 0)
}
