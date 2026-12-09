package metadata

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Compiled expressions recognize common archive naming
// conventions without recompiling patterns for every book.
var (
	whitespacePattern        = regexp.MustCompile(`\s+`)
	squareSuffixPattern      = regexp.MustCompile(`\s*\[[^\[\]]*\]\s*$`)
	parenthesisSuffixPattern = regexp.MustCompile(`\s*\(([^()]*)\)\s*$`)

	// Edition dates retain their year while separating
	// edition annotations from series titles.
	editionYearPattern = regexp.MustCompile(
		`(?i)^((?:18|19|20|21)[0-9]{2})\s*[,.;-]\s*[0-9]+(?:st|nd|rd|th)\s+edition$`,
	)

	publicationYearPattern = regexp.MustCompile(`^(18|19|20|21)[0-9]{2}$`)
	issueCountPattern      = regexp.MustCompile(`(?i)^of\s+[0-9]+$`)
	coverCountPattern      = regexp.MustCompile(`(?i)^[0-9]+\s+covers?$`)
)

// archiveStem removes the archive extension and normalizes
// path separators independently of the operating system.
func archiveStem(filename string) string {
	filename = strings.ReplaceAll(filename, "\\", "/")
	filename = path.Base(filename)

	return strings.TrimSuffix(
		filename,
		path.Ext(filename),
	)
}

// normalizeWhitespace collapses repeated whitespace while
// preserving punctuation and the original title casing.
func normalizeWhitespace(value string) string {
	return strings.TrimSpace(
		whitespacePattern.ReplaceAllString(value, " "),
	)
}

// parsePublicationYear recognizes a standalone publication
// year without interpreting series ranges as issue dates.
func parsePublicationYear(value string) *int {
	value = strings.TrimSpace(value)

	if match := editionYearPattern.FindStringSubmatch(value); len(match) == 2 {
		value = match[1]
	}

	if !publicationYearPattern.MatchString(value) {
		return nil
	}

	year, err := strconv.Atoi(value)
	if err != nil {
		return nil
	}

	return &year
}

// isReleaseAnnotation identifies common distribution,
// scanning and cover-count annotations.
//
// Unknown parenthetical text is preserved to avoid removing
// legitimate series identifiers such as "(UK)".
func isReleaseAnnotation(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))

	switch value {
	case "digital", "hd", "webrip", "hd-webrip",
		"c2c", "cm", "convention edition", "f",
		"akraa", "hiba", "panini", "marvel books",
		"jtr", "firewarriors", "gird", "abraxsis-ocd",
		"digital sd", "convention exclusive",
		"udon club variant", "udon club variant only":
		return true
	}

	if issueCountPattern.MatchString(value) ||
		coverCountPattern.MatchString(value) {
		return true
	}

	for _, marker := range []string{
		"minutemen",
		"empire",
		"dart hscanner",
		"darthscanner",
		"dcp",
		"webrip",
	} {
		if strings.Contains(value, marker) {
			return true
		}
	}

	return false
}

// cleanArchiveTitle removes recognized trailing release
// annotations and extracts an explicit publication year.
//
// Unknown annotations are retained rather than discarded
// through overly aggressive title normalization.
func cleanArchiveTitle(filename string) (string, *int) {
	title := archiveStem(filename)
	var year *int

	for {
		before := title

		title = strings.TrimSpace(title)

		if squareSuffixPattern.MatchString(title) {
			title = squareSuffixPattern.ReplaceAllString(title, "")
			continue
		}

		match := parenthesisSuffixPattern.FindStringSubmatch(title)

		if len(match) == 2 {
			if parsed := parsePublicationYear(match[1]); parsed != nil {
				if year == nil {
					year = parsed
				}

				title = strings.TrimSuffix(title, match[0])
				continue
			}

			if isReleaseAnnotation(match[1]) {
				title = strings.TrimSuffix(title, match[0])
				continue
			}
		}

		if title == before {
			break
		}
	}

	return normalizeWhitespace(title), year
}

// normalizeIssueNumber removes leading zeroes from the
// numeric prefix while preserving fractional and variant
// issue identifiers such as "1.5" and "12A".
func normalizeIssueNumber(value string) string {
	value = strings.TrimSpace(value)

	end := 0
	for end < len(value) &&
		value[end] >= '0' &&
		value[end] <= '9' {
		end++
	}

	if end == 0 {
		return value
	}

	prefix := strings.TrimLeft(value[:end], "0")
	if prefix == "" {
		prefix = "0"
	}

	return prefix + value[end:]
}
