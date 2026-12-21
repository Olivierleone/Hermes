package metadata

import (
	"context"
	"encoding/xml"
	"fmt"
	"path"
	"strconv"
	"strings"

	"hermes/internal/archive"
)

type showcaseComicInfo struct {
	XMLName xml.Name `xml:"ComicInfo"`
	Pages   []struct {
		Image string `xml:"Image,attr"`
		Type  string `xml:"Type,attr"`
	} `xml:"Pages>Page"`
}

// DetectShowcaseComicInfoCandidates accepts explicit cover
// annotations only when archive and reader ordering agree.
// All results remain suggestions requiring confirmation.
func DetectShowcaseComicInfoCandidates(
	ctx context.Context,
	data []byte,
	book archive.Book,
	order archive.PageOrderEvidence,
) ([]ShowcaseCandidate, error) {
	result := make([]ShowcaseCandidate, 0)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(data) > archive.MaxComicInfoSize {
		return nil, archive.ErrComicInfoTooLarge
	}

	if !order.Matches ||
		order.PageCount != book.PageCount() ||
		book.PageCount() < 1 ||
		book.PageCount() > archive.MaxArchivePages {
		return result, nil
	}

	var document showcaseComicInfo

	if err := xml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("parse showcase ComicInfo: %w", err)
	}

	counts := make(map[string]int)
	pageUsage := make(map[int]int)
	seen := make(map[string]bool)

	for _, entry := range document.Pages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		index, err := strconv.Atoi(strings.TrimSpace(entry.Image))

		if err != nil || index < 0 || index >= book.PageCount() {
			continue
		}

		pageUsage[index+1]++

		var surface string

		switch strings.ToLower(strings.TrimSpace(entry.Type)) {
		case "frontcover":
			surface = "front"
		case "backcover":
			surface = "back"
		default:
			continue
		}

		key := fmt.Sprintf("%s:%d", surface, index)

		if seen[key] {
			continue
		}

		seen[key] = true
		counts[surface]++

		if len(result) >= MaxShowcaseCandidates {
			continue
		}

		name, err := book.PageName(index)
		if err != nil {
			return nil, err
		}

		result = append(result, ShowcaseCandidate{
			Surface:    surface,
			SourcePage: index + 1,
			Filename: path.Base(
				strings.ReplaceAll(name, "\\", "/"),
			),
			Evidence:       "comicinfo",
			ReviewRequired: true,
		})
	}

	for i := range result {
		candidate := &result[i]

		if counts[candidate.Surface] > 1 ||
			pageUsage[candidate.SourcePage] > 1 {
			candidate.Evidence = "ambiguous_comicinfo"
		}
	}

	return result, nil
}

// MergeShowcaseCandidates combines metadata and filename
// evidence without automatically choosing a book surface.
func MergeShowcaseCandidates(
	groups ...[]ShowcaseCandidate,
) []ShowcaseCandidate {
	result := make([]ShowcaseCandidate, 0)
	positions := make(map[string]int)
	counts := make(map[string]int)
	pageSurfaces := make(map[int]map[string]bool)

	for _, group := range groups {
		for _, candidate := range group {
			if candidate.SourcePage < 1 {
				continue
			}

			switch candidate.Surface {
			case "front", "spine", "back", "wraparound", "unspecified":
			default:
				continue
			}

			key := fmt.Sprintf(
				"%s:%d", candidate.Surface, candidate.SourcePage,
			)

			if index, exists := positions[key]; exists {
				if index >= 0 {
					existing := &result[index]

					if (existing.Evidence == "comicinfo" &&
						candidate.Evidence == "filename") ||
						(existing.Evidence == "filename" &&
							candidate.Evidence == "comicinfo") {
						existing.Evidence = "corroborated"
					} else if strings.HasPrefix(candidate.Evidence, "ambiguous_") {
						existing.Evidence = candidate.Evidence
					}
				}

				continue
			}

			counts[candidate.Surface]++

			if pageSurfaces[candidate.SourcePage] == nil {
				pageSurfaces[candidate.SourcePage] = make(map[string]bool)
			}

			if candidate.Surface != "unspecified" {
				pageSurfaces[candidate.SourcePage][candidate.Surface] = true
			}

			if len(result) >= MaxShowcaseCandidates {
				positions[key] = -1
				continue
			}

			positions[key] = len(result)
			candidate.ReviewRequired = true
			result = append(result, candidate)
		}
	}

	for i := range result {
		candidate := &result[i]

		if len(pageSurfaces[candidate.SourcePage]) > 1 {
			candidate.Evidence = "conflicting_surface"
		} else if counts[candidate.Surface] > 1 {
			candidate.Evidence = "multiple_candidates"
		}
	}

	return result
}
