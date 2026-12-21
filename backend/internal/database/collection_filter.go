package database

import "errors"

var ErrCollectionFilter = errors.New("invalid collection filter")

// CollectionFilterCondition returns a fixed SQL predicate.
func CollectionFilterCondition(filter string) (string, error) {
	if filter == "" {
		return "", nil
	}

	confirmed := `EXISTS (
        SELECT 1
        FROM collected_editions ce
        WHERE ce.book_id = books.id
          AND ce.source_modified = books.modified
          AND ce.source_size = books.size
          AND EXISTS (
              SELECT 1
              FROM collected_edition_issues ci
              WHERE ci.book_id = ce.book_id
          )
    )`

	omnibus := `(
        instr(lower(books.title), 'omnibus') > 0
        OR EXISTS (
            SELECT 1
            FROM book_metadata m
            WHERE m.book_id = books.id
              AND m.source_modified = books.modified
              AND m.source_size = books.size
              AND instr(lower(m.series), 'omnibus') > 0
        )
    )`

	scope := `EXISTS (
        SELECT 1
        FROM libraries l
        WHERE l.id = books.library_id
          AND l.type = 'comics'
    ) AND lower(books.format) IN ('cbz', 'cbr')`

	var predicate string

	switch filter {
	case "all":
		predicate = "(" + confirmed + " OR " + omnibus + ")"
	case "omnibus":
		predicate = omnibus
	case "confirmed":
		predicate = confirmed
	default:
		return "", ErrCollectionFilter
	}

	return "(" + scope + " AND " + predicate + ")", nil
}
