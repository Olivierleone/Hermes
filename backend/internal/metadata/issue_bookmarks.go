package metadata

import (
	"context"
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"hermes/internal/archive"
	"hermes/internal/database"
)

// comicInfoBookmarkDocument contains embedded page metadata
// without changing the existing descriptive metadata parser.
type comicInfoBookmarkDocument struct {
	XMLName xml.Name `xml:"ComicInfo"`

	Pages []comicInfoBookmark `xml:"Pages>Page"`
}

// comicInfoBookmark describes an explicitly annotated image.
type comicInfoBookmark struct {
	Image    string `xml:"Image,attr"`
	Type     string `xml:"Type,attr"`
	Bookmark string `xml:"Bookmark,attr"`
}

// DetectIssueBookmarks resolves explicitly identified issue
// bookmarks against known collected-edition contents.
//
// Results use one-based reader indexes. The caller must
// establish that XML image order matches reader page order
// before persisting any detected location.
func DetectIssueBookmarks(
	ctx context.Context,
	data []byte,
	pageCount int,
	issues []database.CollectedIssue,
) ([]IssueBoundary, error) {
	result := make([]IssueBoundary, 0)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(data) > archive.MaxComicInfoSize {
		return nil, archive.ErrComicInfoTooLarge
	}

	if pageCount < 1 ||
		pageCount > archive.MaxArchivePages {
		return result, nil
	}

	var document comicInfoBookmarkDocument

	if err := xml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf(
			"parse issue bookmarks: %w", err,
		)
	}

	expected := make(map[string][]int)

	for index, issue := range issues {
		comic := issue.Comic

		if comic.NumberKind != "issue" ||
			comic.PublicationYear == nil ||
			comic.StartYear == nil {
			continue
		}

		key := issueBoundaryKey(
			comic.Series,
			comic.Number,
			strconv.Itoa(*comic.PublicationYear),
		)

		expected[key] = append(expected[key], index)
	}

	candidates := make(map[int][]IssueBoundary)
	pageUsage := make(map[int]int)

	for _, entry := range document.Pages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		image, err := strconv.Atoi(
			strings.TrimSpace(entry.Image),
		)

		if err != nil || image < 0 ||
			image >= pageCount {
			continue
		}

		page := image + 1

		pageUsage[page]++

		match := issueFolderPattern.FindStringSubmatch(
			strings.TrimSpace(entry.Bookmark),
		)

		if len(match) != 4 {
			continue
		}

		key := issueBoundaryKey(
			match[1], match[2], match[3],
		)

		if len(expected[key]) != 1 {
			continue
		}

		index := expected[key][0]
		issue := issues[index]

		if issue.PageStart != nil &&
			*issue.PageStart != page {
			continue
		}

		candidate := IssueBoundary{
			Position:  index + 1,
			PageStart: page,
			Evidence:  "comicinfo_issue_bookmark",
		}

		if strings.EqualFold(
			strings.TrimSpace(entry.Type),
			"FrontCover",
		) {
			candidate.CoverPage = page
		}

		candidates[index] = append(
			candidates[index], candidate,
		)
	}

	for _, matches := range candidates {
		if len(matches) != 1 {
			continue
		}

		candidate := matches[0]

		if pageUsage[candidate.PageStart] != 1 {
			continue
		}

		result = append(result, candidate)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Position < result[j].Position
	})

	return result, nil
}

// MergeIssueBoundaryEvidence combines independent sources.
//
// Conflicting offsets or cover positions are rejected rather
// than silently preferring one detection method.
func MergeIssueBoundaryEvidence(
	groups ...[]IssueBoundary,
) []IssueBoundary {
	merged := make(map[int]IssueBoundary)
	conflicts := make(map[int]bool)

	for _, group := range groups {
		for _, candidate := range group {
			if candidate.Position < 1 ||
				candidate.PageStart < 1 ||
				candidate.CoverPage < 0 {
				continue
			}

			position := candidate.Position

			if conflicts[position] {
				continue
			}

			existing, found := merged[position]

			if !found {
				merged[position] = candidate
				continue
			}

			if existing.PageStart != candidate.PageStart ||
				(existing.CoverPage > 0 &&
					candidate.CoverPage > 0 &&
					existing.CoverPage != candidate.CoverPage) {
				conflicts[position] = true
				delete(merged, position)
				continue
			}

			if existing.CoverPage == 0 {
				existing.CoverPage = candidate.CoverPage
			}

			if existing.Evidence != candidate.Evidence {
				existing.Evidence = "corroborated_issue_boundary"
			}

			merged[position] = existing
		}
	}

	// Different issue identities cannot claim the same start.
	pageOwners := make(map[int]int)

	for position, candidate := range merged {
		if owner, exists := pageOwners[candidate.PageStart]; exists {
			conflicts[owner] = true
			conflicts[position] = true
		} else {
			pageOwners[candidate.PageStart] = position
		}
	}

	result := make([]IssueBoundary, 0, len(merged))

	for position, candidate := range merged {
		if !conflicts[position] {
			result = append(result, candidate)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Position < result[j].Position
	})

	return result
}
