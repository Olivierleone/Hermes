package metadata

import (
	"context"
	"strings"
	"testing"

	"hermes/internal/archive"
	"hermes/internal/database"
)

// detectTestBookmarks supplies an isolated XML fixture.
func detectTestBookmarks(
	entries string,
	count int,
) ([]IssueBoundary, error) {
	data := []byte(
		"<ComicInfo><Pages>" +
			entries +
			"</Pages></ComicInfo>",
	)

	return DetectIssueBookmarks(
		context.Background(),
		data,
		count,
		[]database.CollectedIssue{
			boundaryIssue("141"),
			boundaryIssue("142"),
		},
	)
}

func TestIssueBookmarkExplicitCover(t *testing.T) {
	result, err := detectTestBookmarks(
		`<Page Image="7" Type="FrontCover"
         Bookmark="X-Men #141 (1981)"/>`,
		100,
	)

	if err != nil || len(result) != 1 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}

	if result[0].PageStart != 8 ||
		result[0].CoverPage != 8 {
		t.Fatalf("incorrect reader index: %+v", result)
	}
}

func TestIssueBookmarkWithoutCover(t *testing.T) {
	result, err := detectTestBookmarks(
		`<Page Image="0" Type="Story"
         Bookmark="X-Men #141 (1981)"/>`,
		100,
	)

	if err != nil || len(result) != 1 ||
		result[0].PageStart != 1 ||
		result[0].CoverPage != 0 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestIssueBookmarkGenericLabelsRejected(t *testing.T) {
	result, err := detectTestBookmarks(
		`<Page Image="0" Bookmark="Chapter 1"/>
         <Page Image="1" Bookmark="Cover"/>
         <Page Image="2" Bookmark="Issue 141"/>`,
		100,
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("generic labels accepted: %+v", result)
	}
}

func TestIssueBookmarkWrongYearRejected(t *testing.T) {
	result, err := detectTestBookmarks(
		`<Page Image="0"
         Bookmark="X-Men #141 (2015)"/>`,
		100,
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("wrong year accepted: %+v", result)
	}
}

func TestIssueBookmarkInvalidIndexes(t *testing.T) {
	result, err := detectTestBookmarks(
		`<Page Image="-1" Bookmark="X-Men #141 (1981)"/>
         <Page Image="100" Bookmark="X-Men #141 (1981)"/>
         <Page Image="bad" Bookmark="X-Men #141 (1981)"/>
         <Page Bookmark="X-Men #141 (1981)"/>`,
		100,
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("invalid indexes accepted: %+v", result)
	}
}

func TestIssueBookmarkDuplicateIssueRejected(t *testing.T) {
	result, err := detectTestBookmarks(
		`<Page Image="7" Bookmark="X-Men #141 (1981)"/>
         <Page Image="9" Bookmark="X-Men #141 (1981)"/>`,
		100,
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("duplicate issue accepted: %+v", result)
	}
}

func TestIssueBookmarkDuplicatePageRejected(t *testing.T) {
	result, err := detectTestBookmarks(
		`<Page Image="7" Bookmark="X-Men #141 (1981)"/>
         <Page Image="7" Bookmark="X-Men #142 (1981)"/>`,
		100,
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("duplicate page accepted: %+v", result)
	}
}

func TestIssueBookmarkMalformedXML(t *testing.T) {
	_, err := DetectIssueBookmarks(
		context.Background(),
		[]byte("<ComicInfo><Pages>"),
		100,
		nil,
	)

	if err == nil {
		t.Fatal("expected invalid XML error")
	}
}

func TestIssueBookmarkSizeLimit(t *testing.T) {
	_, err := DetectIssueBookmarks(
		context.Background(),
		[]byte(strings.Repeat(
			"x", archive.MaxComicInfoSize+1,
		)),
		100,
		nil,
	)

	if err != archive.ErrComicInfoTooLarge {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestIssueBookmarkExistingOffsetProtected(t *testing.T) {
	issue := boundaryIssue("141")

	page := 30
	issue.PageStart = &page

	result, err := DetectIssueBookmarks(
		context.Background(),
		[]byte(`<ComicInfo><Pages>
         <Page Image="7" Bookmark="X-Men #141 (1981)"/>
         </Pages></ComicInfo>`),
		100,
		[]database.CollectedIssue{issue},
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("existing offset was not protected")
	}
}

func TestMergeIssueBoundaryAgreement(t *testing.T) {
	result := MergeIssueBoundaryEvidence(
		[]IssueBoundary{
			{
				Position:  1,
				PageStart: 8,
				Evidence:  "explicit_issue_folder",
			},
		},
		[]IssueBoundary{
			{
				Position:  1,
				PageStart: 8,
				CoverPage: 8,
				Evidence:  "comicinfo_issue_bookmark",
			},
		},
	)

	if len(result) != 1 ||
		result[0].CoverPage != 8 ||
		result[0].Evidence != "corroborated_issue_boundary" {
		t.Fatalf("unexpected merged evidence: %+v", result)
	}
}

func TestMergeIssueBoundaryConflict(t *testing.T) {
	result := MergeIssueBoundaryEvidence(
		[]IssueBoundary{
			{Position: 1, PageStart: 8},
		},
		[]IssueBoundary{
			{Position: 1, PageStart: 9},
		},
	)

	if len(result) != 0 {
		t.Fatalf("conflicting offsets accepted: %+v", result)
	}
}

func TestMergeIssueBoundarySharedPage(t *testing.T) {
	result := MergeIssueBoundaryEvidence(
		[]IssueBoundary{
			{Position: 1, PageStart: 8},
			{Position: 2, PageStart: 8},
		},
	)

	if len(result) != 0 {
		t.Fatalf("shared issue start accepted: %+v", result)
	}
}

func TestMergeIssueBoundaryCoverConflict(t *testing.T) {
	result := MergeIssueBoundaryEvidence(
		[]IssueBoundary{
			{Position: 1, PageStart: 8, CoverPage: 8},
		},
		[]IssueBoundary{
			{Position: 1, PageStart: 8, CoverPage: 9},
		},
	)

	if len(result) != 0 {
		t.Fatalf("conflicting covers accepted: %+v", result)
	}
}
