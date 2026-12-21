package database

import (
	"database/sql"
	"strings"
)

// CollectionPublisher represents an effective publisher
// and the number of matching collected editions.
type CollectionPublisher struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// collectionPublisherExpression resolves explicit metadata
// without opening archives or inferring fictional universes.
//
// NULL overrides inherit extracted metadata.
// Explicit empty overrides remain unknown.
func collectionPublisherExpression() string {
	return `TRIM(COALESCE(
        (
            SELECT o.publisher
            FROM book_metadata_overrides o
            WHERE o.book_id = books.id
        ),
        (
            SELECT m.publisher
            FROM book_metadata m
            WHERE m.book_id = books.id
              AND m.source_modified = books.modified
              AND m.source_size = books.size
        ),
        ''
    ))`
}

// collectionPublisherCondition returns a parameterized
// predicate. An empty filter selects every publisher.
func collectionPublisherCondition(
	publisher string,
) (string, []any) {
	publisher = strings.TrimSpace(publisher)

	if publisher == "" {
		return "", nil
	}

	expression := collectionPublisherExpression()

	if publisher == "unknown" {
		return expression + " = ''", nil
	}

	return "lower(" + expression + ") = ?",
		[]any{strings.ToLower(
			strings.TrimPrefix(publisher, "publisher:"),
		)}
}

// ListCollectionPublishers lists publisher options across
// available collected editions before pagination.
func ListCollectionPublishers(
	db *sql.DB,
	collection string,
	libraryID string,
) ([]CollectionPublisher, error) {
	result := make([]CollectionPublisher, 0)

	if collection == "" {
		collection = "all"
	}

	condition, err := CollectionFilterCondition(collection)
	if err != nil {
		return result, err
	}

	conditions := []string{
		"books.available = 1",
		condition,
	}

	args := make([]any, 0)

	if strings.TrimSpace(libraryID) != "" {
		conditions = append(
			conditions, "books.library_id = ?",
		)
		args = append(args, strings.TrimSpace(libraryID))
	}

	query := `
WITH collection_publishers AS (
    SELECT ` + collectionPublisherExpression() + ` AS publisher
    FROM books
    WHERE ` + strings.Join(conditions, " AND ") + `
)
SELECT
    lower(publisher),
    MIN(publisher),
    COUNT(*)
FROM collection_publishers
GROUP BY lower(publisher)
ORDER BY
    CASE WHEN lower(publisher) = '' THEN 1 ELSE 0 END,
    lower(publisher)
`

	rows, err := db.Query(query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var item CollectionPublisher
		var value string

		if err := rows.Scan(
			&value, &item.Label, &item.Count,
		); err != nil {
			return result, err
		}

		if value == "" {
			item.Value = "unknown"
			item.Label = "Unknown publisher"
		} else {
			item.Value = "publisher:" + value
		}

		result = append(result, item)
	}

	return result, rows.Err()
}
