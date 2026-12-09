package database

import (
	"database/sql"
	"sort"
	"strings"
)

// StoryArcSuggestion represents a potential storyline
// discovered from current book metadata.
type StoryArcSuggestion struct {
	Name        string   `json:"name"`
	Publisher   string   `json:"publisher"`
	BookIDs     []string `json:"bookIds"`
	BookCount   int      `json:"bookCount"`
	SeriesCount int      `json:"seriesCount"`
	Provenance  string   `json:"provenance"`
}

// storyArcGroup collects related metadata without
// treating membership as a confirmed reading order.
type storyArcGroup struct {
	suggestion StoryArcSuggestion
	books      map[string]bool
	series     map[string]bool
}

// DiscoverStoryArcs groups available books using effective
// story arc metadata, including manual metadata overrides.
//
// Groups are separated by publisher to reduce unrelated
// matches. No chronological relationships are inferred.
func DiscoverStoryArcs(
	db *sql.DB,
) ([]StoryArcSuggestion, error) {
	rows, err := db.Query(`
SELECT
    b.id,
    COALESCE(o.story_arc, m.story_arc, ''),
    COALESCE(o.publisher, m.publisher, ''),
    COALESCE(o.series, m.series, '')
FROM books b

LEFT JOIN book_metadata m
    ON m.book_id = b.id
    AND m.source_modified = b.modified
    AND m.source_size = b.size

LEFT JOIN book_metadata_overrides o
    ON o.book_id = b.id

WHERE b.available = 1
  AND trim(COALESCE(o.story_arc, m.story_arc, '')) <> ''

ORDER BY b.id
`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	groups := make(map[string]*storyArcGroup)

	for rows.Next() {
		var bookID string
		var storyArc string
		var publisher string
		var series string

		if err := rows.Scan(
			&bookID,
			&storyArc,
			&publisher,
			&series,
		); err != nil {
			return nil, err
		}

		publisher = strings.TrimSpace(publisher)
		series = strings.TrimSpace(series)

		// Preserve commas because they may belong to
		// actual story arc titles.
		storyArc = strings.ReplaceAll(storyArc, ";", "\n")

		for _, value := range strings.Split(storyArc, "\n") {
			name := strings.Join(strings.Fields(value), " ")

			if name == "" {
				continue
			}

			key := strings.ToLower(publisher) +
				"\x00" + strings.ToLower(name)

			group := groups[key]

			if group == nil {
				group = &storyArcGroup{
					suggestion: StoryArcSuggestion{
						Name:       name,
						Publisher:  publisher,
						BookIDs:    make([]string, 0),
						Provenance: "metadata",
					},
					books:  make(map[string]bool),
					series: make(map[string]bool),
				}

				groups[key] = group
			}

			if !group.books[bookID] {
				group.books[bookID] = true

				group.suggestion.BookIDs = append(
					group.suggestion.BookIDs,
					bookID,
				)
			}

			if series != "" {
				group.series[strings.ToLower(series)] = true
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]StoryArcSuggestion, 0)

	for _, group := range groups {
		if len(group.books) < 2 {
			continue
		}

		group.suggestion.BookCount = len(group.books)
		group.suggestion.SeriesCount = len(group.series)

		result = append(result, group.suggestion)
	}

	sort.Slice(result, func(i, j int) bool {
		a := result[i]
		b := result[j]

		if a.BookCount != b.BookCount {
			return a.BookCount > b.BookCount
		}

		if a.Name != b.Name {
			return a.Name < b.Name
		}

		return a.Publisher < b.Publisher
	})

	return result, nil
}
