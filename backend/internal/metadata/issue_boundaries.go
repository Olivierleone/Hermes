package metadata

import (
	"context"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"hermes/internal/archive"
	"hermes/internal/database"
)

// IssueBoundary describes an explicitly identified issue
// location within a naturally sorted comic archive.
//
// PageStart and CoverPage are one-based reader indexes.
// A zero CoverPage means no original cover was identified.
type IssueBoundary struct {
	Position  int
	PageStart int
	CoverPage int
	Evidence  string
}

// issueFolderPattern requires an explicit issue number
// and publication year rather than guessing from page numbers.
var issueFolderPattern = regexp.MustCompile(
	`(?i)^(.+?)\s+(?:#|issue\s+)([0-9]+[a-z]?)\s*\(((?:18|19|20|21)[0-9]{2})\)$`,
)

// issueCoverPattern recognizes explicitly identified
// cover filenames rather than treating page one as a cover.
var issueCoverPattern = regexp.MustCompile(
	`(?i)^(?:[0-9]+[-_ .]+)?(?:front[-_ ]?)?cover$`,
)

// issueBoundaryKey normalizes an explicit issue identity
// without using an omnibus printing year.
func issueBoundaryKey(
	series, number, year string,
) string {
	series = strings.ToLower(
		strings.Join(strings.Fields(series), " "),
	)

	series = strings.TrimPrefix(series, "the ")

	number = normalizeIssueNumber(
		strings.ToLower(strings.TrimSpace(number)),
	)

	return series + "\x00" + number + "\x00" + year
}

// issueFolderIdentity finds one unambiguous issue-labelled
// directory in an archive entry path.
func issueFolderIdentity(name string) (string, string) {
	normalized := strings.ReplaceAll(name, "\\", "/")
	directory := path.Dir(normalized)

	parts := strings.Split(directory, "/")

	key := ""
	folder := ""

	for index, part := range parts {
		match := issueFolderPattern.FindStringSubmatch(
			strings.TrimSpace(part),
		)

		if len(match) != 4 {
			continue
		}

		// Nested competing issue labels are ambiguous.
		if key != "" {
			return "", ""
		}

		key = issueBoundaryKey(
			match[1], match[2], match[3],
		)

		folder = strings.Join(parts[:index+1], "/")
	}

	return key, folder
}

// boundaryCandidate tracks one contiguous, explicitly
// labelled issue folder in reader order.
type boundaryCandidate struct {
	folder    string
	first     int
	last      int
	cover     int
	ambiguous bool
}

// DetectIssueBoundaries examines archive entry names only.
//
// It never opens image streams, estimates issue lengths,
// replaces verified offsets or assumes that page one
// contains the original cover.
func DetectIssueBoundaries(
	ctx context.Context,
	book archive.Book,
	issues []database.CollectedIssue,
) ([]IssueBoundary, error) {
	result := make([]IssueBoundary, 0)

	if book.PageCount() <= 0 ||
		book.PageCount() > archive.MaxArchivePages {
		return result, nil
	}

	expected := make(map[string][]int)

	for index, issue := range issues {
		comic := issue.Comic

		if comic.NumberKind != "issue" ||
			comic.PublicationYear == nil ||
			comic.StartYear == nil ||
			strings.TrimSpace(comic.Series) == "" ||
			strings.TrimSpace(comic.Number) == "" {
			continue
		}

		year := *comic.PublicationYear

		if year < 1800 || year > 2199 {
			continue
		}

		key := issueBoundaryKey(
			comic.Series,
			comic.Number,
			formatBoundaryYear(year),
		)

		expected[key] = append(expected[key], index)
	}

	candidates := make(map[string]*boundaryCandidate)

	for index := 0; index < book.PageCount(); index++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		name, err := book.PageName(index)

		if err != nil {
			return nil, err
		}

		key, folder := issueFolderIdentity(name)

		if key == "" || len(expected[key]) != 1 {
			continue
		}

		page := index + 1

		candidate, exists := candidates[key]

		if !exists {
			candidate = &boundaryCandidate{
				folder: folder,
				first:  page,
				last:   page,
			}

			candidates[key] = candidate
		} else {
			if candidate.folder != folder ||
				candidate.last+1 != page {
				candidate.ambiguous = true
			}

			candidate.last = page
		}

		normalized := strings.ReplaceAll(name, "\\", "/")
		base := path.Base(normalized)

		stem := strings.TrimSuffix(
			base, path.Ext(base),
		)

		if issueCoverPattern.MatchString(stem) {
			if candidate.cover != 0 {
				candidate.ambiguous = true
			}

			candidate.cover = page
		}
	}

	for key, candidate := range candidates {
		if candidate.ambiguous ||
			candidate.last <= candidate.first {
			continue
		}

		index := expected[key][0]
		issue := issues[index]

		if issue.PageStart != nil &&
			*issue.PageStart != candidate.first {
			continue
		}

		result = append(result, IssueBoundary{
			Position:  index + 1,
			PageStart: candidate.first,
			CoverPage: candidate.cover,
			Evidence:  "explicit_issue_folder",
		})
	}

	// Preserve collected-edition position order without
	// assuming that it matches physical archive order.
	sortIssueBoundaries(result)

	return result, nil
}

// formatBoundaryYear converts an explicit publication year
// to its decimal representation.
func formatBoundaryYear(year int) string {
	return strconv.Itoa(year)
}

// sortIssueBoundaries provides deterministic output.
func sortIssueBoundaries(boundaries []IssueBoundary) {
	sort.Slice(boundaries, func(i, j int) bool {
		return boundaries[i].Position <
			boundaries[j].Position
	})
}
