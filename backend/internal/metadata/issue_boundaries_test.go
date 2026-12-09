package metadata

import (
	"context"
	"fmt"
	"io"
	"testing"

	"hermes/internal/database"
)

// boundaryFixture supplies page names without reading images.
type boundaryFixture []string

func (b boundaryFixture) PageCount() int {
	return len(b)
}

func (b boundaryFixture) PageName(index int) (string, error) {
	if index < 0 || index >= len(b) {
		return "", fmt.Errorf("invalid page")
	}

	return b[index], nil
}

func (b boundaryFixture) OpenPage(index int) (io.ReadCloser, error) {
	panic("boundary detection must not decompress images")
}

func (b boundaryFixture) Close() error {
	return nil
}

// boundaryIssue creates an isolated original issue identity.
func boundaryIssue(number string) database.CollectedIssue {
	start := 1963
	year := 1981

	return database.CollectedIssue{
		Comic: database.ComicReference{
			Series:          "The X-Men",
			Number:          number,
			NumberKind:      "issue",
			Publisher:       "Marvel",
			StartYear:       &start,
			PublicationYear: &year,
		},
	}
}

func TestIssueBoundaryExplicitFolders(t *testing.T) {
	book := boundaryFixture{
		"00-introduction.jpg",
		"X-Men #141 (1981)/00-cover.jpg",
		"X-Men #141 (1981)/01.jpg",
		"X-Men #141 (1981)/02.jpg",
		"X-Men #142 (1981)/00-cover.jpg",
		"X-Men #142 (1981)/01.jpg",
	}

	result, err := DetectIssueBoundaries(
		context.Background(),
		book,
		[]database.CollectedIssue{
			boundaryIssue("141"),
			boundaryIssue("142"),
		},
	)

	if err != nil || len(result) != 2 {
		t.Fatalf("unexpected boundaries: %+v, %v", result, err)
	}

	if result[0].PageStart != 2 ||
		result[0].CoverPage != 2 ||
		result[1].PageStart != 5 ||
		result[1].CoverPage != 5 {
		t.Fatalf("incorrect reader indexes: %+v", result)
	}
}

func TestIssueBoundaryNoGuessedOffsets(t *testing.T) {
	book := boundaryFixture{
		"001.jpg",
		"002.jpg",
		"003.jpg",
		"004.jpg",
	}

	result, err := DetectIssueBoundaries(
		context.Background(),
		book,
		[]database.CollectedIssue{boundaryIssue("141")},
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("unexpected guessed boundary: %+v", result)
	}
}

func TestIssueBoundaryWrongPublicationYear(t *testing.T) {
	book := boundaryFixture{
		"X-Men #141 (2015)/cover.jpg",
		"X-Men #141 (2015)/01.jpg",
	}

	result, err := DetectIssueBoundaries(
		context.Background(),
		book,
		[]database.CollectedIssue{boundaryIssue("141")},
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("incorrect edition accepted: %+v", result)
	}
}

func TestIssueBoundaryNoAssumedCover(t *testing.T) {
	book := boundaryFixture{
		"X-Men #141 (1981)/001.jpg",
		"X-Men #141 (1981)/002.jpg",
	}

	result, err := DetectIssueBoundaries(
		context.Background(),
		book,
		[]database.CollectedIssue{boundaryIssue("141")},
	)

	if err != nil || len(result) != 1 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}

	if result[0].PageStart != 1 ||
		result[0].CoverPage != 0 {
		t.Fatalf("cover was guessed: %+v", result)
	}
}

func TestIssueBoundaryDuplicateFolders(t *testing.T) {
	book := boundaryFixture{
		"first/X-Men #141 (1981)/cover.jpg",
		"first/X-Men #141 (1981)/01.jpg",
		"second/X-Men #141 (1981)/cover.jpg",
		"second/X-Men #141 (1981)/01.jpg",
	}

	result, err := DetectIssueBoundaries(
		context.Background(),
		book,
		[]database.CollectedIssue{boundaryIssue("141")},
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("duplicate folders accepted: %+v", result)
	}
}

func TestIssueBoundaryPreservesExistingLocation(t *testing.T) {
	issue := boundaryIssue("141")
	existing := 25
	issue.PageStart = &existing

	book := boundaryFixture{
		"X-Men #141 (1981)/cover.jpg",
		"X-Men #141 (1981)/01.jpg",
	}

	result, err := DetectIssueBoundaries(
		context.Background(),
		book,
		[]database.CollectedIssue{issue},
	)

	if err != nil || len(result) != 0 ||
		*issue.PageStart != 25 {
		t.Fatalf("existing location was not protected")
	}
}

func TestIssueBoundaryAmbiguousIdentity(t *testing.T) {
	first := boundaryIssue("141")
	second := boundaryIssue("141")

	otherRun := 2015
	second.Comic.StartYear = &otherRun

	book := boundaryFixture{
		"X-Men #141 (1981)/cover.jpg",
		"X-Men #141 (1981)/01.jpg",
	}

	result, err := DetectIssueBoundaries(
		context.Background(),
		book,
		[]database.CollectedIssue{first, second},
	)

	if err != nil || len(result) != 0 {
		t.Fatalf("ambiguous identity accepted: %+v", result)
	}
}

func TestIssueBoundaryCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	_, err := DetectIssueBoundaries(
		ctx,
		boundaryFixture{"001.jpg"},
		[]database.CollectedIssue{boundaryIssue("141")},
	)

	if err == nil {
		t.Fatal("expected cancelled detection")
	}
}
