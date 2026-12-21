package api

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"hermes/internal/database"
	"hermes/internal/offline"
)

type statisticsTestCatalog struct {
	total   int
	calls   int
	alter   func(*offline.RealityIssuePage)
	failure error
}

func (c *statisticsTestCatalog) ListRealityIssues(
	ctx context.Context,
	id int64,
	limit, offset int,
) (offline.RealityIssuePage, error) {
	c.calls++

	if err := ctx.Err(); err != nil {
		return offline.RealityIssuePage{}, err
	}

	if c.failure != nil {
		return offline.RealityIssuePage{}, c.failure
	}

	page := offline.RealityIssuePage{
		RealityID: id,
		Total:     c.total,
		Limit:     limit,
		Offset:    offset,
		Issues:    make([]offline.RealityIssue, 0),
	}

	year := 1963

	for index := offset; index < min(offset+limit, c.total); index++ {
		page.Issues = append(
			page.Issues,
			offline.RealityIssue{
				ID:              int64(index + 1),
				SeriesID:        1,
				Series:          "The X-Men",
				Number:          fmt.Sprint(index + 1),
				StartYear:       &year,
				Publisher:       "Marvel",
				PublicationDate: "1981-01-01",
			},
		)
	}

	if c.alter != nil {
		c.alter(&page)
	}

	return page, nil
}

type statisticsTestMatcher struct {
	calls     int
	processed int
	maxBatch  int
	alter     func([]database.RealityOwnership) []database.RealityOwnership
	failure   error
	cancel    context.CancelFunc
}

func (m *statisticsTestMatcher) MatchBatch(
	ctx context.Context,
	references []database.ComicReference,
) ([]database.RealityOwnership, error) {
	m.calls++

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if m.failure != nil {
		return nil, m.failure
	}

	m.maxBatch = max(m.maxBatch, len(references))

	result := make(
		[]database.RealityOwnership,
		len(references),
	)

	for index, reference := range references {
		if reference.Series != "The X-Men" ||
			reference.NumberKind != "unknown" ||
			reference.Publisher != "Marvel" ||
			reference.StartYear == nil ||
			*reference.StartYear != 1963 ||
			reference.PublicationYear == nil ||
			*reference.PublicationYear != 1981 ||
			reference.Number != fmt.Sprint(m.processed+1) {
			return nil, errors.New("incorrect catalog reference")
		}

		switch m.processed % 7 {
		case 0:
			result[index] = database.RealityOwnership{
				Status:      "matched",
				BookID:      "completed",
				Completed:   true,
				CurrentPage: 20,
			}

		case 1:
			result[index] = database.RealityOwnership{
				Status:      "matched",
				BookID:      "reading",
				CurrentPage: 5,
			}

		case 2:
			result[index] = database.RealityOwnership{
				Status: "matched",
				BookID: "unread",
			}

		case 3:
			result[index] = database.RealityOwnership{
				Status:           "matched",
				BookID:           "omnibus",
				CollectedEdition: true,
				Completed:        true,
				CurrentPage:      500,
			}

		case 4:
			result[index].Status = "missing"

		case 5:
			result[index].Status = "ambiguous"

		case 6:
			result[index].Status = "uncertain"
		}

		m.processed++
	}

	if m.alter != nil {
		result = m.alter(result)
	}

	if m.cancel != nil {
		m.cancel()
	}

	return result, nil
}

func TestRealityStatisticsMultiplePages(t *testing.T) {
	catalog := &statisticsTestCatalog{total: 427}
	matcher := &statisticsTestMatcher{}

	result, err := aggregateRealityStatistics(
		context.Background(), catalog, matcher, 1,
	)

	expected := RealityStatistics{
		RealityID:       1,
		Total:           427,
		Owned:           244,
		Standalone:      183,
		Collected:       61,
		Completed:       61,
		InProgress:      61,
		Unread:          61,
		ProgressUnknown: 61,
		Missing:         61,
		Ambiguous:       61,
		Uncertain:       61,
	}

	if err != nil || !reflect.DeepEqual(result, expected) {
		t.Fatalf("unexpected statistics: %+v, %v", result, err)
	}

	if catalog.calls != 3 ||
		matcher.calls != 3 ||
		matcher.processed != 427 ||
		matcher.maxBatch != 200 {
		t.Fatalf(
			"incorrect batching: catalog=%d matcher=%+v",
			catalog.calls, matcher,
		)
	}
}

func TestRealityStatisticsEmptyReality(t *testing.T) {
	catalog := &statisticsTestCatalog{}
	matcher := &statisticsTestMatcher{}

	result, err := aggregateRealityStatistics(
		context.Background(), catalog, matcher, 1,
	)

	if err != nil ||
		result != (RealityStatistics{RealityID: 1}) ||
		catalog.calls != 1 ||
		matcher.calls != 0 {
		t.Fatalf("unexpected empty statistics: %+v %v", result, err)
	}
}

func TestRealityStatisticsExactPageBoundary(t *testing.T) {
	catalog := &statisticsTestCatalog{total: 400}
	matcher := &statisticsTestMatcher{}

	result, err := aggregateRealityStatistics(
		context.Background(), catalog, matcher, 1,
	)

	if err != nil ||
		result.Total != 400 ||
		catalog.calls != 2 ||
		matcher.calls != 2 ||
		matcher.processed != 400 {
		t.Fatalf("incorrect page boundary: %+v %v", result, err)
	}
}

func TestRealityStatisticsInvalidReality(t *testing.T) {
	catalog := &statisticsTestCatalog{total: 7}
	matcher := &statisticsTestMatcher{}

	result, err := aggregateRealityStatistics(
		context.Background(), catalog, matcher, 0,
	)

	if !errors.Is(err, offline.ErrInvalidRealityQuery) ||
		result != (RealityStatistics{}) ||
		catalog.calls != 0 ||
		matcher.calls != 0 {
		t.Fatalf("invalid identity accepted: %+v %v", result, err)
	}
}

func TestRealityStatisticsLimit(t *testing.T) {
	catalog := &statisticsTestCatalog{
		total: realityStatisticsIssueLimit + 1,
	}

	matcher := &statisticsTestMatcher{}

	result, err := aggregateRealityStatistics(
		context.Background(), catalog, matcher, 1,
	)

	if !errors.Is(err, errRealityStatisticsLimit) ||
		result != (RealityStatistics{}) ||
		matcher.calls != 0 {
		t.Fatalf("oversized reality accepted: %+v %v", result, err)
	}
}

func TestRealityStatisticsInvalidCatalogPages(t *testing.T) {
	cases := []struct {
		name  string
		alter func(*offline.RealityIssuePage)
	}{
		{
			"WrongReality",
			func(p *offline.RealityIssuePage) {
				p.RealityID++
			},
		},
		{
			"WrongOffset",
			func(p *offline.RealityIssuePage) {
				p.Offset++
			},
		},
		{
			"WrongLimit",
			func(p *offline.RealityIssuePage) {
				p.Limit--
			},
		},
		{
			"NegativeTotal",
			func(p *offline.RealityIssuePage) {
				p.Total = -1
			},
		},
		{
			"IncompletePage",
			func(p *offline.RealityIssuePage) {
				p.Issues = p.Issues[:len(p.Issues)-1]
			},
		},
		{
			"DuplicateIssue",
			func(p *offline.RealityIssuePage) {
				p.Issues[1].ID = p.Issues[0].ID
			},
		},
		{
			"UnorderedIssues",
			func(p *offline.RealityIssuePage) {
				p.Issues[0], p.Issues[1] =
					p.Issues[1], p.Issues[0]
			},
		},
		{
			"InvalidIssueID",
			func(p *offline.RealityIssuePage) {
				p.Issues[0].ID = 0
			},
		},
		{
			"ChangedTotal",
			func(p *offline.RealityIssuePage) {
				if p.Offset > 0 {
					p.Total++
				}
			},
		},
		{
			"DuplicateAcrossPages",
			func(p *offline.RealityIssuePage) {
				if p.Offset > 0 {
					p.Issues[0].ID = int64(p.Offset)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			catalog := &statisticsTestCatalog{
				total: 427,
				alter: tc.alter,
			}

			result, err := aggregateRealityStatistics(
				context.Background(),
				catalog,
				&statisticsTestMatcher{},
				1,
			)

			if err == nil || result != (RealityStatistics{}) {
				t.Fatalf("invalid page accepted: %+v %v", result, err)
			}
		})
	}
}

func TestRealityStatisticsInvalidOwnership(t *testing.T) {
	cases := []struct {
		name  string
		alter func([]database.RealityOwnership) []database.RealityOwnership
	}{
		{
			"IncompleteBatch",
			func(items []database.RealityOwnership) []database.RealityOwnership {
				return items[:len(items)-1]
			},
		},
		{
			"UnknownStatus",
			func(items []database.RealityOwnership) []database.RealityOwnership {
				items[0].Status = "unsupported"
				return items
			},
		},
		{
			"MissingBookIdentity",
			func(items []database.RealityOwnership) []database.RealityOwnership {
				items[0].BookID = ""
				return items
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := aggregateRealityStatistics(
				context.Background(),
				&statisticsTestCatalog{total: 7},
				&statisticsTestMatcher{alter: tc.alter},
				1,
			)

			if err == nil || result != (RealityStatistics{}) {
				t.Fatalf("invalid ownership accepted: %+v %v", result, err)
			}
		})
	}
}

func TestRealityStatisticsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	catalog := &statisticsTestCatalog{total: 427}
	matcher := &statisticsTestMatcher{cancel: cancel}

	result, err := aggregateRealityStatistics(
		ctx, catalog, matcher, 1,
	)

	if !errors.Is(err, context.Canceled) ||
		result != (RealityStatistics{}) ||
		catalog.calls != 1 ||
		matcher.calls != 1 {
		t.Fatalf("cancelled aggregation continued: %+v %v", result, err)
	}
}

func TestRealityStatisticsAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	catalog := &statisticsTestCatalog{total: 7}
	matcher := &statisticsTestMatcher{}

	result, err := aggregateRealityStatistics(
		ctx, catalog, matcher, 1,
	)

	if !errors.Is(err, context.Canceled) ||
		result != (RealityStatistics{}) ||
		catalog.calls != 0 ||
		matcher.calls != 0 {
		t.Fatalf("cancelled request accepted: %+v %v", result, err)
	}
}

func TestRealityStatisticsDependencyFailure(t *testing.T) {
	failure := errors.New("fixture dependency failure")

	cases := []struct {
		name    string
		catalog *statisticsTestCatalog
		matcher *statisticsTestMatcher
	}{
		{
			"Catalog",
			&statisticsTestCatalog{failure: failure},
			&statisticsTestMatcher{},
		},
		{
			"Matcher",
			&statisticsTestCatalog{total: 7},
			&statisticsTestMatcher{failure: failure},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := aggregateRealityStatistics(
				context.Background(),
				tc.catalog,
				tc.matcher,
				1,
			)

			if !errors.Is(err, failure) ||
				result != (RealityStatistics{}) {
				t.Fatalf("failure swallowed: %+v %v", result, err)
			}
		})
	}
}

func TestRealityStatisticsOmnibusProgressUnknown(t *testing.T) {
	var result RealityStatistics

	result.Total = 39

	for index := 0; index < 39; index++ {
		err := result.add(database.RealityOwnership{
			Status:           "matched",
			BookID:           "same-omnibus",
			CollectedEdition: true,
			Completed:        true,
			CurrentPage:      899,
		})

		if err != nil {
			t.Fatal(err)
		}
	}

	if err := result.validate(); err != nil {
		t.Fatal(err)
	}

	if result.Owned != 39 ||
		result.Collected != 39 ||
		result.ProgressUnknown != 39 ||
		result.Completed != 0 ||
		result.InProgress != 0 ||
		result.Unread != 0 {
		t.Fatalf("archive progress incorrectly inferred: %+v", result)
	}
}

func TestRealityStatisticsRejectsInconsistentCounts(t *testing.T) {
	result := RealityStatistics{
		Total:      10,
		Owned:      5,
		Missing:    5,
		Standalone: 5,
		Completed:  6,
	}

	if result.validate() == nil {
		t.Fatal("contradictory counts accepted")
	}
}
