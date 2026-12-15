package database

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// AutomaticReadingEntry represents an owned comic or an
// explicitly identified missing reading-order position.
type AutomaticReadingEntry struct {
	PublicationYear *int   `json:"publicationYear"`
	BookID          string `json:"bookId"`
	Title           string `json:"title"`
	Position        string `json:"position"`
	Missing         bool   `json:"missing"`
	Completed       bool   `json:"completed"`
}

// AutomaticReadingOrder represents a generated reading plan.
// Its provenance describes the evidence, not canonical chronology.
type AutomaticReadingOrder struct {
	StartYear      *int                    `json:"startYear"`
	EndYear        *int                    `json:"endYear"`
	DateBasis      string                  `json:"dateBasis"`
	ID             string                  `json:"id"`
	Name           string                  `json:"name"`
	Publisher      string                  `json:"publisher"`
	Kind           string                  `json:"kind"`
	Provenance     string                  `json:"provenance"`
	Status         string                  `json:"status"`
	Entries        []AutomaticReadingEntry `json:"entries"`
	UniverseIDs    []string                `json:"universeIds"`
	ExpectedCount  *int                    `json:"expectedCount"`
	CompletedCount int                     `json:"completedCount"`
	MissingCount   int                     `json:"missingCount"`
	NextBookID     string                  `json:"nextBookId"`
	NextPosition   string                  `json:"nextPosition"`
	NextMissing    bool                    `json:"nextMissing"`
}

// automaticOrderID derives a stable identity independently
// of collection size, reading progress and archive availability.
func automaticOrderID(kind, publisher, name string) string {
	key := kind + "\x00" +
		normalizeComicMatchText(publisher) + "\x00" +
		normalizeComicMatchText(name)

	digest := sha256.Sum256([]byte(key))

	return hex.EncodeToString(digest[:])
}

// buildAutomaticReadingOrder converts explicit local evidence
// into a reading plan without inventing missing issue identities.
func buildAutomaticReadingOrder(
	local LocalReadingOrder,
	completed map[string]bool,
	memberships map[string][]string,
) AutomaticReadingOrder {
	result := AutomaticReadingOrder{
		ID: automaticOrderID(
			local.Kind, local.Publisher, local.Name,
		),
		Name:          local.Name,
		Publisher:     local.Publisher,
		Kind:          local.Kind,
		Provenance:    "embedded_metadata",
		Status:        "suggested",
		Entries:       make([]AutomaticReadingEntry, 0),
		UniverseIDs:   make([]string, 0),
		ExpectedCount: local.ExpectedCount,
	}

	if local.Conflicting {
		result.Status = "conflicting"
	}

	universeSet := make(map[string]bool)

	for _, entry := range local.Entries {
		item := AutomaticReadingEntry{
			BookID:    entry.BookID,
			Title:     entry.Title,
			Position:  entry.Position,
			Completed: completed[entry.BookID],
		}

		result.Entries = append(result.Entries, item)

		if item.Completed {
			result.CompletedCount++
		}

		for _, id := range memberships[entry.BookID] {
			universeSet[id] = true
		}
	}

	if !local.Conflicting {
		for _, position := range local.MissingPositions {
			result.Entries = append(
				result.Entries,
				AutomaticReadingEntry{
					Title: fmt.Sprintf(
						"Unknown comic - reading position %d",
						position,
					),
					Position: strconv.Itoa(position),
					Missing:  true,
				},
			)

			result.MissingCount++
		}
	}

	for id := range universeSet {
		result.UniverseIDs = append(result.UniverseIDs, id)
	}

	sort.Strings(result.UniverseIDs)

	sort.SliceStable(result.Entries, func(i, j int) bool {
		a, b := result.Entries[i], result.Entries[j]

		comparison := CompareIssueNumbers(
			a.Position, b.Position,
		)

		if comparison != 0 {
			return comparison < 0
		}

		return a.BookID < b.BookID
	})

	// Conflicting evidence must not produce a reading recommendation.
	if local.Conflicting {
		return result
	}

	// Do not silently skip missing required positions.
	for _, entry := range result.Entries {
		if entry.Completed {
			continue
		}

		result.NextPosition = entry.Position

		if entry.Missing {
			result.NextMissing = true
		} else {
			result.NextBookID = entry.BookID
		}

		break
	}

	return result
}

// DiscoverAutomaticReadingOrders creates current reading plans
// from stored metadata, effective universe membership and progress.
//
// This operation does not modify persistent timelines or archives.
func DiscoverAutomaticReadingOrdersForUser(userID string,
	db *sql.DB,
	universeID string,
) ([]AutomaticReadingOrder, error) {
	orders, err := DiscoverLocalReadingOrders(db)

	if err != nil {
		return nil, err
	}

	completed := make(map[string]bool)

	rows, err := db.Query(`
SELECT rp.book_id
FROM ` + progressSource(userID) + ` rp
JOIN books b ON b.id = rp.book_id
WHERE b.available = 1 AND rp.completed = 1
`)

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var id string

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}

		completed[id] = true
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	memberships := make(map[string][]string)

	rows, err = db.Query(
		effectiveUniverseMembership,
		UniverseRuleVersion,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var universe, book, source, evidence string

		if err := rows.Scan(
			&universe, &book, &source, &evidence,
		); err != nil {
			return nil, err
		}

		memberships[book] = append(
			memberships[book], universe,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	universeID = strings.TrimSpace(universeID)

	result := make([]AutomaticReadingOrder, 0)

	for _, order := range orders {
		plan := buildAutomaticReadingOrder(
			order, completed, memberships,
		)

		include := universeID == ""

		if universeID == UnclassifiedUniverseID {
			include = len(plan.UniverseIDs) == 0
		} else if universeID != "" {
			for _, id := range plan.UniverseIDs {
				if id == universeID {
					include = true
					break
				}
			}
		}

		if include {
			result = append(result, plan)
		}
	}

	return result, nil
}
func DiscoverAutomaticReadingOrders(db *sql.DB, universeID string) ([]AutomaticReadingOrder, error) {
	return DiscoverAutomaticReadingOrdersForUser("", db, universeID)
}
