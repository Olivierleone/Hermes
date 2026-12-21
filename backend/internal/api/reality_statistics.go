package api

import (
	"context"
	"errors"
	"fmt"

	"hermes/internal/database"
	"hermes/internal/offline"
)

const (
	realityStatisticsBatchSize  = 200
	realityStatisticsIssueLimit = 100000
)

var errRealityStatisticsLimit = errors.New(
	"reality statistics issue limit exceeded",
)

// RealityStatistics describes verified local coverage of
// documented catalog issues, independently of pagination.
//
// Counts refer to original catalog issues, not archive files.
type RealityStatistics struct {
	RealityID       int64 `json:"realityId"`
	Total           int   `json:"total"`
	Owned           int   `json:"owned"`
	Standalone      int   `json:"standalone"`
	Collected       int   `json:"collected"`
	Completed       int   `json:"completed"`
	InProgress      int   `json:"inProgress"`
	Unread          int   `json:"unread"`
	ProgressUnknown int   `json:"progressUnknown"`
	Missing         int   `json:"missing"`
	Ambiguous       int   `json:"ambiguous"`
	Uncertain       int   `json:"uncertain"`
}

// add records exactly one documented issue.
func (s *RealityStatistics) add(
	ownership database.RealityOwnership,
) error {
	switch ownership.Status {
	case "matched":
		if ownership.BookID == "" {
			return errors.New("matched issue has no book identity")
		}

		s.Owned++

		if ownership.CollectedEdition {
			s.Collected++
			s.ProgressUnknown++
			return nil
		}

		s.Standalone++

		switch {
		case ownership.Completed:
			s.Completed++
		case ownership.CurrentPage > 1:
			s.InProgress++
		default:
			s.Unread++
		}

	case "missing":
		s.Missing++

	case "ambiguous":
		s.Ambiguous++

	case "uncertain":
		s.Uncertain++

	default:
		return fmt.Errorf(
			"unsupported reality ownership status: %q",
			ownership.Status,
		)
	}

	return nil
}

// validate prevents incomplete or contradictory counts
// from being presented as complete reality statistics.
func (s RealityStatistics) validate() error {
	if s.Total != s.Owned+s.Missing+s.Ambiguous+s.Uncertain ||
		s.Owned != s.Standalone+s.Collected ||
		s.Standalone != s.Completed+s.InProgress+s.Unread ||
		s.Collected != s.ProgressUnknown {
		return errors.New("inconsistent reality statistics")
	}

	return nil
}

// realityStatisticsCatalog allows bounded catalog access
// and isolated aggregation tests.
type realityStatisticsCatalog interface {
	ListRealityIssues(
		context.Context, int64, int, int,
	) (offline.RealityIssuePage, error)
}

// realityStatisticsMatcher resolves one bounded batch
// against an already captured ownership snapshot.
type realityStatisticsMatcher interface {
	MatchBatch(
		context.Context,
		[]database.ComicReference,
	) ([]database.RealityOwnership, error)
}

// aggregateRealityStatistics calculates complete coverage
// without retaining a library database transaction.
//
// The offline catalog is accessed one bounded page at a time.
func aggregateRealityStatistics(
	ctx context.Context,
	catalog realityStatisticsCatalog,
	matcher realityStatisticsMatcher,
	realityID int64,
) (RealityStatistics, error) {
	var empty RealityStatistics

	if realityID < 1 {
		return empty, offline.ErrInvalidRealityQuery
	}

	result := RealityStatistics{
		RealityID: realityID,
	}

	var previousIssueID int64

	for offset := 0; ; {
		if err := ctx.Err(); err != nil {
			return empty, err
		}

		page, err := catalog.ListRealityIssues(
			ctx,
			realityID,
			realityStatisticsBatchSize,
			offset,
		)

		if err != nil {
			return empty, err
		}

		if page.RealityID != realityID ||
			page.Offset != offset ||
			page.Limit != realityStatisticsBatchSize ||
			page.Total < 0 {
			return empty, errors.New(
				"invalid reality statistics catalog page",
			)
		}

		if page.Total > realityStatisticsIssueLimit {
			return empty, errRealityStatisticsLimit
		}

		if offset == 0 {
			result.Total = page.Total
		} else if result.Total != page.Total {
			return empty, errors.New(
				"reality catalog changed during aggregation",
			)
		}

		expected := min(
			realityStatisticsBatchSize,
			result.Total-offset,
		)

		if expected < 0 || len(page.Issues) != expected {
			return empty, errors.New(
				"incomplete reality statistics catalog page",
			)
		}

		if len(page.Issues) == 0 {
			break
		}

		references := make(
			[]database.ComicReference, len(page.Issues),
		)

		for index, issue := range page.Issues {
			if err := ctx.Err(); err != nil {
				return empty, err
			}

			if issue.ID <= previousIssueID {
				return empty, errors.New(
					"duplicate or unordered reality issue identity",
				)
			}

			previousIssueID = issue.ID

			references[index] = database.ComicReference{
				Series:     issue.Series,
				Number:     issue.Number,
				NumberKind: "unknown",
				Publisher:  issue.Publisher,
				StartYear:  issue.StartYear,
				PublicationYear: realityPublicationYear(
					issue.PublicationDate,
				),
			}
		}

		ownership, err := matcher.MatchBatch(
			ctx, references,
		)

		if err != nil {
			return empty, err
		}

		if len(ownership) != len(references) {
			return empty, errors.New(
				"incomplete reality ownership batch",
			)
		}

		for _, item := range ownership {
			if err := ctx.Err(); err != nil {
				return empty, err
			}

			if err := result.add(item); err != nil {
				return empty, err
			}
		}

		offset += len(page.Issues)

		if offset == result.Total {
			break
		}
	}

	if err := ctx.Err(); err != nil {
		return empty, err
	}

	if err := result.validate(); err != nil {
		return empty, err
	}

	return result, nil
}
