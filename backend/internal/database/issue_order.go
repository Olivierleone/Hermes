package database

import (
	"regexp"
	"strconv"
	"strings"
)

// issueNumberPattern recognizes numeric issue identifiers
// with optional decimal values and letter suffixes.
var issueNumberPattern = regexp.MustCompile(
	`^(-?[0-9]+(?:\.[0-9]+)?)([a-z]*)$`,
)

// issueSortKey represents a normalized issue identifier
// used exclusively for reading order comparisons.
type issueSortKey struct {
	category int
	number   float64
	suffix   string
	text     string
}

// parseIssueSortKey classifies numbered, special and
// missing issue identifiers without changing metadata.
func parseIssueSortKey(value string) issueSortKey {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.TrimSpace(strings.TrimPrefix(value, "#"))

	if value == "" {
		return issueSortKey{category: 2}
	}

	match := issueNumberPattern.FindStringSubmatch(value)

	if len(match) == 3 {
		number, err := strconv.ParseFloat(match[1], 64)

		if err == nil {
			return issueSortKey{
				category: 0,
				number:   number,
				suffix:   match[2],
				text:     value,
			}
		}
	}

	return issueSortKey{
		category: 1,
		text:     value,
	}
}

// CompareIssueNumbers compares issue identifiers using
// numeric values, letter suffixes and deterministic
// fallback ordering.
//
// Returns -1, 0 or 1.
func CompareIssueNumbers(a, b string) int {
	left := parseIssueSortKey(a)
	right := parseIssueSortKey(b)

	if left.category < right.category {
		return -1
	}

	if left.category > right.category {
		return 1
	}

	if left.category == 0 {
		if left.number < right.number {
			return -1
		}

		if left.number > right.number {
			return 1
		}

		return strings.Compare(left.suffix, right.suffix)
	}

	return strings.Compare(left.text, right.text)
}
