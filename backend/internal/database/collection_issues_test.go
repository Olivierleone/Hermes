package database

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
)

func collectionTestStep(series, number, kind string, position int) JourneyStep {
	var step JourneyStep
	step.Position = position
	step.Comic.Series = series
	step.Comic.Number = number
	step.Comic.NumberKind = kind
	return step
}

func reversedCollectionFixture(count int) []JourneyStep {
	items := make([]JourneyStep, 0, count)

	for position := 1; position <= count; position++ {
		items = append(items, collectionTestStep(
			"Ultimate Spider-Man",
			strconv.Itoa(count-position+1),
			"issue",
			position,
		))
	}

	return items
}

func TestCollectionGlobalPagination(t *testing.T) {
	cases := []struct {
		offset int
		count  int
		first  int
	}{
		{0, 48, 1},
		{48, 48, 49},
		{96, 24, 97},
		{120, 0, 0},
		{1000, 0, 0},
		{-1, 0, 0},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("offset_%d", tc.offset), func(t *testing.T) {
			items := reversedCollectionFixture(120)
			page := collectionIssuePage(items, tc.offset)

			if len(page) != tc.count {
				t.Fatalf("got %d issues, want %d", len(page), tc.count)
			}

			if page == nil {
				t.Fatal("expected non-nil page")
			}

			for i, step := range page {
				expected := tc.first + i

				if step.Comic.Number != strconv.Itoa(expected) {
					t.Fatalf("issue %d: got %s, want %d",
						i, step.Comic.Number, expected)
				}

				if step.Position != 121-expected {
					t.Fatalf("original position changed for issue %d", expected)
				}
			}
		})
	}
}

func TestCollectionPaginationCoverage(t *testing.T) {
	seen := map[int]bool{}

	for offset := 0; offset < 120; offset += collectionIssuePageSize {
		page := collectionIssuePage(
			reversedCollectionFixture(120), offset,
		)

		for _, step := range page {
			if seen[step.Position] {
				t.Fatalf("duplicate position %d", step.Position)
			}

			seen[step.Position] = true
		}
	}

	if len(seen) != 120 {
		t.Fatalf("got %d unique issues, want 120", len(seen))
	}
}

func TestCollectionNaturalIssueOrder(t *testing.T) {
	numbers := []string{
		"10", "2B", "", "3", "1.5",
		"2A", "11", "0", "-1", "1", "2", "2.5",
	}

	items := []JourneyStep{}

	for i, number := range numbers {
		items = append(items, collectionTestStep(
			"Spider-Man", number, "issue", i+1,
		))
	}

	page := collectionIssuePage(items, 0)
	actual := []string{}

	for _, step := range page {
		actual = append(actual, step.Comic.Number)
	}

	expected := []string{
		"-1", "0", "1", "1.5", "2", "2A",
		"2B", "2.5", "3", "10", "11", "",
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("got %v, want %v", actual, expected)
	}
}

func TestCollectionAnnualAndSeriesOrder(t *testing.T) {
	items := []JourneyStep{
		collectionTestStep("X-Men", "1", "issue", 1),
		collectionTestStep("Avengers", "1", "annual", 2),
		collectionTestStep("Avengers", "10", "issue", 3),
		collectionTestStep("Avengers", "2", "annual", 4),
		collectionTestStep("Avengers", "2", "issue", 5),
		collectionTestStep(" avengers ", "1", "issue", 6),
	}

	page := collectionIssuePage(items, 0)
	actual := []int{}

	for _, step := range page {
		actual = append(actual, step.Position)
	}

	expected := []int{6, 5, 3, 2, 4, 1}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("got positions %v, want %v", actual, expected)
	}
}

func TestCollectionEquivalentNumbersPreservePositions(t *testing.T) {
	items := []JourneyStep{
		collectionTestStep("Batman", "001", "issue", 9),
		collectionTestStep("Batman", "1", "issue", 3),
		collectionTestStep("Batman", "#1", "issue", 6),
		collectionTestStep("Batman", "2", "issue", 1),
	}

	page := collectionIssuePage(items, 0)
	actual := []int{}

	for _, step := range page {
		actual = append(actual, step.Position)
	}

	expected := []int{3, 6, 9, 1}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("got positions %v, want %v", actual, expected)
	}
}

func TestCollectionEmptyAndExactPage(t *testing.T) {
	empty := collectionIssuePage(nil, 0)

	if empty == nil || len(empty) != 0 {
		t.Fatal("expected non-nil empty page")
	}

	items := reversedCollectionFixture(48)

	if len(collectionIssuePage(items, 0)) != 48 {
		t.Fatal("expected full first page")
	}

	if len(collectionIssuePage(items, 48)) != 0 {
		t.Fatal("expected empty second page")
	}
}

func TestCollectionIdentityPreservation(t *testing.T) {
	items := reversedCollectionFixture(60)

	for i := range items {
		items[i].ID = fmt.Sprintf("step-%d", items[i].Position)
		items[i].IssueID = fmt.Sprintf("issue-%d", items[i].Position)
		items[i].Completed = items[i].Position%2 == 0
	}

	page := collectionIssuePage(items, 0)

	for _, step := range page {
		if step.ID != fmt.Sprintf("step-%d", step.Position) {
			t.Fatal("step identity changed")
		}

		if step.IssueID != fmt.Sprintf("issue-%d", step.Position) {
			t.Fatal("issue identity changed")
		}

		if step.Completed != (step.Position%2 == 0) {
			t.Fatal("completion state changed")
		}
	}
}
