package database

import (
	"database/sql"
	"sort"
	"strconv"
	"strings"
)

// LocalReadingOrderEntry represents an embedded reading
// order hint associated with an available local book.
type LocalReadingOrderEntry struct {
	BookID   string `json:"bookId"`
	Title    string `json:"title"`
	Position string `json:"position"`
}

// LocalReadingOrder represents a potential reading order
// discovered from embedded metadata.
type LocalReadingOrder struct {
	Name             string                   `json:"name"`
	Publisher        string                   `json:"publisher"`
	Kind             string                   `json:"kind"`
	Provenance       string                   `json:"provenance"`
	Entries          []LocalReadingOrderEntry `json:"entries"`
	ExpectedCount    *int                     `json:"expectedCount"`
	MissingPositions []int                    `json:"missingPositions"`
	Conflicting      bool                     `json:"conflicting"`
}

// localReadingOrderGroup tracks evidence and conflicting
// numbering within a potential reading order.
type localReadingOrderGroup struct {
	order         LocalReadingOrder
	positions     map[string]string
	countConflict bool
}

// DiscoverLocalReadingOrders retrieves explicit embedded
// reading-order hints without opening source archives.
//
// Conflicting positions are retained for manual review.
// Discovered orders are suggestions, not verified continuity.
func DiscoverLocalReadingOrders(
	db *sql.DB,
) ([]LocalReadingOrder, error) {
	rows, err := db.Query(`
SELECT
    b.id,
    ` + bookDisplayTitle("b") + `,
    COALESCE(o.publisher, m.publisher, ''),
    r.alternate_series,
    r.alternate_number,
    r.alternate_count,
    COALESCE(o.story_arc, m.story_arc, ''),
    CASE
        WHEN o.story_arc IS NULL OR o.story_arc = m.story_arc
        THEN r.story_arc_number
        ELSE ''
    END

FROM book_reading_metadata r

JOIN books b
    ON b.id = r.book_id
    AND b.modified = r.source_modified
    AND b.size = r.source_size

JOIN book_metadata m
    ON m.book_id = b.id
    AND m.source_modified = b.modified
    AND m.source_size = b.size

LEFT JOIN book_metadata_overrides o
    ON o.book_id = b.id

WHERE b.available = 1
  AND (
      (trim(r.alternate_series) <> ''
       AND trim(r.alternate_number) <> '')
      OR
      (trim(m.story_arc) <> ''
       AND trim(r.story_arc_number) <> ''
       AND (o.story_arc IS NULL OR o.story_arc = m.story_arc))
  )

ORDER BY b.id
`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	groups := make(map[string]*localReadingOrderGroup)

	for rows.Next() {
		var bookID, title, publisher string
		var alternateSeries, alternateNumber string
		var storyArc, storyArcNumber string
		var alternateCount *int

		err := rows.Scan(
			&bookID,
			&title,
			&publisher,
			&alternateSeries,
			&alternateNumber,
			&alternateCount,
			&storyArc,
			&storyArcNumber,
		)

		if err != nil {
			return nil, err
		}

		addLocalReadingOrderHint(
			groups, alternateSeries, publisher,
			"alternate_series", alternateNumber,
			bookID, title, alternateCount,
		)

		// Multiple arc names cannot safely be associated
		// with one numbering value.
		if !strings.ContainsAny(storyArc, ";\n,") {
			addLocalReadingOrderHint(
				groups, storyArc, publisher,
				"story_arc", storyArcNumber,
				bookID, title, nil,
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]LocalReadingOrder, 0)

	for _, group := range groups {
		if len(group.order.Entries) < 2 {
			continue
		}

		finalizeLocalReadingOrder(group)

		result = append(result, group.order)
	}

	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]

		if a.Name != b.Name {
			return a.Name < b.Name
		}

		if a.Publisher != b.Publisher {
			return a.Publisher < b.Publisher
		}

		return a.Kind < b.Kind
	})

	return result, nil
}

// addLocalReadingOrderHint groups explicit numbering
// evidence without silently discarding duplicate positions.
func addLocalReadingOrderHint(
	groups map[string]*localReadingOrderGroup,
	name, publisher, kind, position string,
	bookID, title string,
	expectedCount *int,
) {
	name = strings.TrimSpace(name)
	position = normalizeComicMatchNumber(position)
	publisher = strings.TrimSpace(publisher)

	if name == "" || position == "" {
		return
	}

	key := kind + "\x00" +
		normalizeComicMatchText(publisher) + "\x00" +
		normalizeComicMatchText(name)

	group := groups[key]

	if group == nil {
		group = &localReadingOrderGroup{
			order: LocalReadingOrder{
				Name:             name,
				Publisher:        publisher,
				Kind:             kind,
				Provenance:       "metadata",
				Entries:          make([]LocalReadingOrderEntry, 0),
				MissingPositions: make([]int, 0),
			},
			positions: make(map[string]string),
		}

		groups[key] = group
	}

	if previous, exists := group.positions[position]; exists {
		if previous != bookID {
			group.order.Conflicting = true
		}
	}

	group.positions[position] = bookID

	group.order.Entries = append(
		group.order.Entries,
		LocalReadingOrderEntry{
			BookID:   bookID,
			Title:    title,
			Position: position,
		},
	)

	if expectedCount != nil && !group.countConflict {
		if group.order.ExpectedCount == nil {
			group.order.ExpectedCount = expectedCount
		} else if *group.order.ExpectedCount != *expectedCount {
			group.order.Conflicting = true
			group.countConflict = true
			group.order.ExpectedCount = nil
		}
	}
}

// finalizeLocalReadingOrder sorts embedded numbering
// and identifies gaps only when the expected count and
// numbering convention provide sufficient evidence.
func finalizeLocalReadingOrder(
	group *localReadingOrderGroup,
) {
	order := &group.order

	sort.SliceStable(order.Entries, func(i, j int) bool {
		a, b := order.Entries[i], order.Entries[j]

		comparison := CompareIssueNumbers(
			a.Position, b.Position,
		)

		if comparison != 0 {
			return comparison < 0
		}

		return a.BookID < b.BookID
	})

	if order.Conflicting ||
		order.ExpectedCount == nil ||
		*order.ExpectedCount > 10000 {
		return
	}

	present := make(map[int]bool)

	for _, entry := range order.Entries {
		number, err := strconv.Atoi(entry.Position)

		if err != nil ||
			number < 1 ||
			number > *order.ExpectedCount {
			return
		}

		present[number] = true
	}

	for number := 1; number <= *order.ExpectedCount; number++ {
		if !present[number] {
			order.MissingPositions = append(
				order.MissingPositions, number,
			)
		}
	}
}
