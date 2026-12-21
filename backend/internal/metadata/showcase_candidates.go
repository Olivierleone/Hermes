package metadata

import (
	"context"
	"path"
	"regexp"
	"strings"

	"hermes/internal/archive"
)

const MaxShowcaseCandidates = 64

type ShowcaseCandidate struct {
	Surface        string `json:"surface"`
	SourcePage     int    `json:"sourcePage"`
	Filename       string `json:"filename"`
	Evidence       string `json:"evidence"`
	ReviewRequired bool   `json:"reviewRequired"`
}

var showcaseSeparators = regexp.MustCompile(`[^a-z0-9]+`)
var showcasePagePrefix = regexp.MustCompile(`^[0-9]+`)
var showcasePageSuffix = regexp.MustCompile(`[0-9]+$`)

// ClassifyShowcaseFilename recognizes explicit artwork labels.
// Generic page numbers and interior spreads are not evidence.
func ClassifyShowcaseFilename(filename string) string {
	filename = strings.ReplaceAll(filename, "\\", "/")
	name := strings.ToLower(path.Base(filename))
	name = strings.TrimSuffix(name, path.Ext(name))
	name = showcaseSeparators.ReplaceAllString(name, "")
	name = showcasePagePrefix.ReplaceAllString(name, "")
	name = showcasePageSuffix.ReplaceAllString(name, "")

	switch name {
	case "frontcover", "coverfront", "bookfrontcover":
		return "front"

	case "backcover", "coverback", "bookbackcover",
		"rearcover":
		return "back"

	case "spine", "bookspine", "coverspine":
		return "spine"

	case "wraparound", "wraparoundcover",
		"dustjacket", "fulljacket", "fullcover",
		"coverwraparound":
		return "wraparound"

	case "cover", "bookcover":
		return "unspecified"

	default:
		return ""
	}
}

// DetectShowcaseFilenameCandidates reads only the existing
// archive page index. No image streams are opened.
func DetectShowcaseFilenameCandidates(
	ctx context.Context,
	book archive.Book,
) ([]ShowcaseCandidate, error) {
	candidates := make([]ShowcaseCandidate, 0)
	counts := make(map[string]int)

	for index := 0; index < book.PageCount(); index++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		name, err := book.PageName(index)
		if err != nil {
			return nil, err
		}

		surface := ClassifyShowcaseFilename(name)
		if surface == "" {
			continue
		}

		counts[surface]++

		if len(candidates) >= MaxShowcaseCandidates {
			continue
		}

		candidates = append(candidates, ShowcaseCandidate{
			Surface:    surface,
			SourcePage: index + 1,
			Filename: path.Base(
				strings.ReplaceAll(name, "\\", "/"),
			),
			Evidence:       "filename",
			ReviewRequired: true,
		})
	}

	for index := range candidates {
		candidate := &candidates[index]

		if counts[candidate.Surface] > 1 {
			candidate.Evidence = "ambiguous_filename"
		}
	}

	return candidates, nil
}
