package database

import (
	"database/sql"
	"strings"
)

// CuratedOrderSummary describes one external reading order
// and its current local collection coverage.
type CuratedOrderSummary struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	PublisherHint string `json:"publisherHint"`

	SourceName      string `json:"sourceName"`
	SourceReference string `json:"sourceReference"`
	SourceVersion   string `json:"sourceVersion"`
	SourcePath      string `json:"sourcePath"`

	EntryCount      int `json:"entryCount"`
	MatchedCount    int `json:"matchedCount"`
	CompletedCount  int `json:"completedCount"`
	MissingCount    int `json:"missingCount"`
	UnresolvedCount int `json:"unresolvedCount"`

	NextPosition int    `json:"nextPosition"`
	NextBookID   string `json:"nextBookId"`
	NextStatus   string `json:"nextStatus"`
}

// CuratedOrdersResult contains a bounded recommendation page.
type CuratedOrdersResult struct {
	Orders          []CuratedOrderSummary `json:"orders"`
	Total           int                   `json:"total"`
	Limit           int                   `json:"limit"`
	Offset          int                   `json:"offset"`
	MatchingPending bool                  `json:"matchingPending"`
}

// CuratedOrderEntry preserves a source reading position
// and its current local matching status.
type CuratedOrderEntry struct {
	Position        int    `json:"position"`
	Series          string `json:"series"`
	Number          string `json:"number"`
	PublicationYear *int   `json:"publicationYear"`
	Status          string `json:"status"`
	BookID          string `json:"bookId"`
	Completed       bool   `json:"completed"`
	Evidence        string `json:"evidence"`
}

// CuratedOrderDetail contains a source sequence page.
type CuratedOrderDetail struct {
	Order           CuratedOrderSummary `json:"order"`
	Entries         []CuratedOrderEntry `json:"entries"`
	Total           int                 `json:"total"`
	Limit           int                 `json:"limit"`
	Offset          int                 `json:"offset"`
	MatchingPending bool                `json:"matchingPending"`
}

// catalogBrowseBounds normalizes pagination limits.
func catalogBrowseBounds(
	limit, offset, fallback int,
) (int, int) {
	if limit < 1 {
		limit = fallback
	}

	if limit > 200 {
		limit = 200
	}

	if offset < 0 {
		offset = 0
	}

	return limit, offset
}

// catalogMatchingPending checks whether local matches
// are invalidated without rebuilding the catalog.
func catalogMatchingPending(tx *sql.Tx) (bool, error) {
	var pending bool

	err := tx.QueryRow(`
SELECT dirty = 1 AND EXISTS (
    SELECT 1 FROM catalog_reading_lists
)
FROM catalog_matching_state
WHERE id = 1
`).Scan(&pending)

	return pending, err
}

// catalogOrderScanner supports both list and detail queries.
type catalogOrderScanner interface {
	Scan(dest ...any) error
}

// scanCuratedOrder decodes a shared source summary.
func scanCuratedOrder(
	row catalogOrderScanner,
	item *CuratedOrderSummary,
) error {
	return row.Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.PublisherHint,
		&item.SourceName,
		&item.SourceReference,
		&item.SourceVersion,
		&item.SourcePath,
		&item.EntryCount,
		&item.MatchedCount,
		&item.CompletedCount,
		&item.UnresolvedCount,
	)
}

const curatedOrderColumns = `
    l.id,
    l.name,
    l.description,
    l.publisher_hint,
    s.name,
    s.reference,
    s.version,
    l.source_path,
    l.entry_count
`

// fillCuratedOrderNext resolves the earliest incomplete
// source position without silently skipping missing issues.
func fillCuratedOrderNextForUser(userID string,
	tx *sql.Tx,
	item *CuratedOrderSummary,
) error {
	item.MissingCount = item.EntryCount -
		item.MatchedCount -
		item.UnresolvedCount

	err := tx.QueryRow(`
SELECT
    e.position,

    CASE WHEN m.status = 'matched'
        AND b.id IS NOT NULL
        THEN b.id ELSE '' END,

    CASE
        WHEN m.status = 'matched' AND b.id IS NOT NULL
            THEN 'matched'
        WHEN m.status IN ('ambiguous', 'uncertain')
            THEN m.status
        ELSE 'missing'
    END

FROM catalog_reading_entries e

LEFT JOIN catalog_comic_matches m
    ON m.comic_id = e.comic_id

LEFT JOIN books b
    ON b.id = m.book_id
    AND b.available = 1

LEFT JOIN `+progressSource(userID)+` rp
    ON rp.book_id = b.id
    AND m.evidence <> 'collected_edition'

WHERE e.list_id = ?
  AND (
      m.status IS NULL
      OR m.status <> 'matched'
      OR b.id IS NULL
      OR COALESCE(rp.completed, 0) = 0
  )

ORDER BY e.position
LIMIT 1
`, item.ID).Scan(
		&item.NextPosition,
		&item.NextBookID,
		&item.NextStatus,
	)

	if err == sql.ErrNoRows {
		item.NextStatus = "completed"
		return nil
	}

	return err
}

// ListCuratedOrders returns relevant external sequences.
//
// Universe relevance is established through matched local
// comics and effective memberships, not publisher folders.
// Reading statistics include the complete source sequence.
func ListCuratedOrdersForUser(userID string,
	db *sql.DB,
	universeID, search string,
	limit, offset int,
) (CuratedOrdersResult, error) {
	limit, offset = catalogBrowseBounds(
		limit, offset, 24,
	)

	result := CuratedOrdersResult{
		Orders: make([]CuratedOrderSummary, 0),
		Limit:  limit,
		Offset: offset,
	}

	tx, err := db.Begin()

	if err != nil {
		return result, err
	}

	defer tx.Rollback()

	if universeID != UnclassifiedUniverseID {
		var exists bool

		err := tx.QueryRow(`
SELECT EXISTS (
    SELECT 1 FROM comic_universes WHERE id = ?
)
`, universeID).Scan(&exists)

		if err != nil {
			return result, err
		}

		if !exists {
			return result, sql.ErrNoRows
		}
	}

	result.MatchingPending, err =
		catalogMatchingPending(tx)

	if err != nil {
		return result, err
	}

	if result.MatchingPending {
		return result, tx.Commit()
	}

	membership := `
SELECT DISTINCT book_id
FROM effective
WHERE universe_id = ?
`

	args := []any{UniverseRuleVersion}

	if universeID == UnclassifiedUniverseID {
		membership = `
SELECT b.id AS book_id
FROM books b
WHERE b.available = 1
  AND NOT EXISTS (
      SELECT 1
      FROM effective u
      WHERE u.book_id = b.id
  )
`
	} else {
		args = append(args, universeID)
	}

	// Materialize membership once per query instead of
	// repeatedly resolving it for each catalog identity.
	prefix := `
WITH effective AS MATERIALIZED (
` + effectiveUniverseMembership + `
),
eligible_books AS MATERIALIZED (
` + membership + `
),
relevant AS MATERIALIZED (
    SELECT DISTINCT e.list_id
    FROM eligible_books eligible
    CROSS JOIN catalog_comic_matches m
        INDEXED BY idx_catalog_matches_book
        ON m.book_id = eligible.book_id
        AND m.book_id IS NOT NULL
        AND m.status = 'matched'
    CROSS JOIN catalog_reading_entries e
        INDEXED BY idx_catalog_entries_comic
        ON e.comic_id = m.comic_id
)
`

	filter := `
WHERE instr(lower(l.name), lower(?)) > 0
   OR instr(lower(l.publisher_hint), lower(?)) > 0
`

	search = strings.TrimSpace(search)

	args = append(args, search, search)

	err = tx.QueryRow(
		prefix+`
SELECT COUNT(*)
FROM relevant r
JOIN catalog_reading_lists l ON l.id = r.list_id
`+filter,
		args...,
	).Scan(&result.Total)

	if err != nil {
		return result, err
	}

	query := prefix + `,
coverage AS MATERIALIZED (
    SELECT
        e.list_id,

        SUM(CASE WHEN m.status = 'matched'
            AND b.id IS NOT NULL
            THEN 1 ELSE 0 END) AS matched_count,

        SUM(CASE WHEN m.status = 'matched'
            AND b.id IS NOT NULL
            AND rp.completed = 1
            AND m.evidence <> 'collected_edition'
            THEN 1 ELSE 0 END) AS completed_count,

        SUM(CASE WHEN m.status IN ('ambiguous', 'uncertain')
            THEN 1 ELSE 0 END) AS unresolved_count

    FROM catalog_comic_matches m

    CROSS JOIN catalog_reading_entries e
        ON e.comic_id = m.comic_id

    CROSS JOIN relevant r
        ON r.list_id = e.list_id

    LEFT JOIN books b
        ON b.id = m.book_id
        AND b.available = 1

    LEFT JOIN ` + progressSource(userID) + ` rp
        ON rp.book_id = b.id

    GROUP BY e.list_id
)

SELECT
` + curatedOrderColumns + `,

    COALESCE(c.matched_count, 0) AS matched_count,
    COALESCE(c.completed_count, 0) AS completed_count,
    COALESCE(c.unresolved_count, 0) AS unresolved_count

FROM relevant r

JOIN catalog_reading_lists l ON l.id = r.list_id
JOIN catalog_sources s ON s.id = l.source_id

LEFT JOIN coverage c ON c.list_id = l.id

` + filter + `

ORDER BY
    CASE
        WHEN COALESCE(c.completed_count, 0) > 0
            AND COALESCE(c.completed_count, 0) < l.entry_count
            THEN 0
        WHEN COALESCE(c.completed_count, 0) = l.entry_count
            THEN 2
        ELSE 1
    END,

    CAST(COALESCE(c.matched_count, 0) AS REAL) /
        l.entry_count DESC,

    COALESCE(c.matched_count, 0) DESC,
    l.name COLLATE NOCASE,
    l.id

LIMIT ? OFFSET ?
`

	args = append(args, limit, offset)

	rows, err := tx.Query(query, args...)

	if err != nil {
		return result, err
	}

	defer rows.Close()

	for rows.Next() {
		var item CuratedOrderSummary

		if err := scanCuratedOrder(rows, &item); err != nil {
			return result, err
		}

		result.Orders = append(result.Orders, item)
	}

	if err := rows.Err(); err != nil {
		return result, err
	}

	if err := rows.Close(); err != nil {
		return result, err
	}

	for i := range result.Orders {
		if err := fillCuratedOrderNextForUser(userID, tx, &result.Orders[i]); err != nil {
			return result, err
		}
	}

	return result, tx.Commit()
}

// GetCuratedOrder retrieves source entries in their
// original sequence with bounded pagination.
func GetCuratedOrderForUser(userID string,
	db *sql.DB,
	id int64,
	limit, offset int,
) (CuratedOrderDetail, error) {
	limit, offset = catalogBrowseBounds(
		limit, offset, 48,
	)

	result := CuratedOrderDetail{
		Entries: make([]CuratedOrderEntry, 0),
		Limit:   limit,
		Offset:  offset,
	}

	tx, err := db.Begin()

	if err != nil {
		return result, err
	}

	defer tx.Rollback()

	result.MatchingPending, err =
		catalogMatchingPending(tx)

	if err != nil {
		return result, err
	}

	query := `
SELECT
` + curatedOrderColumns + `,

    COALESCE(SUM(CASE WHEN m.status = 'matched'
        AND b.id IS NOT NULL THEN 1 ELSE 0 END), 0),

    COALESCE(SUM(CASE WHEN m.status = 'matched'
        AND b.id IS NOT NULL AND rp.completed = 1
        THEN 1 ELSE 0 END), 0),

    COALESCE(SUM(CASE WHEN m.status IN ('ambiguous', 'uncertain')
        THEN 1 ELSE 0 END), 0)

FROM catalog_reading_lists l
JOIN catalog_sources s ON s.id = l.source_id
JOIN catalog_reading_entries e ON e.list_id = l.id

LEFT JOIN catalog_comic_matches m
    ON m.comic_id = e.comic_id AND ? = 0

LEFT JOIN books b
    ON b.id = m.book_id AND b.available = 1

LEFT JOIN ` + progressSource(userID) + ` rp ON rp.book_id = b.id
    AND m.evidence <> 'collected_edition'

WHERE l.id = ?
GROUP BY l.id
`

	err = scanCuratedOrder(
		tx.QueryRow(query, result.MatchingPending, id),
		&result.Order,
	)

	if err != nil {
		return result, err
	}

	result.Total = result.Order.EntryCount

	if result.MatchingPending {
		result.Order.NextStatus = "pending"
	} else if err := fillCuratedOrderNextForUser(userID, tx, &result.Order); err != nil {
		return result, err
	}

	rows, err := tx.Query(`
SELECT
    e.position,
    c.series_name,
    c.issue_number,
    c.publication_year,

    CASE
        WHEN ? THEN 'pending'
        WHEN m.status = 'matched' AND b.id IS NOT NULL
            THEN 'matched'
        WHEN m.status IN ('ambiguous', 'uncertain')
            THEN m.status
        ELSE 'missing'
    END,

    COALESCE(b.id, ''),
    COALESCE(rp.completed, 0),
    COALESCE(m.evidence, '')

FROM catalog_reading_entries e

JOIN catalog_comics c ON c.id = e.comic_id

LEFT JOIN catalog_comic_matches m
    ON m.comic_id = c.id AND ? = 0

LEFT JOIN books b
    ON b.id = m.book_id
    AND b.available = 1
    AND m.status = 'matched'

LEFT JOIN `+progressSource(userID)+` rp
    ON rp.book_id = b.id
    AND m.evidence <> 'collected_edition'

WHERE e.list_id = ?

ORDER BY e.position
LIMIT ? OFFSET ?
`,
		result.MatchingPending,
		result.MatchingPending,
		id, limit, offset,
	)

	if err != nil {
		return result, err
	}

	defer rows.Close()

	for rows.Next() {
		var item CuratedOrderEntry

		if err := rows.Scan(
			&item.Position,
			&item.Series,
			&item.Number,
			&item.PublicationYear,
			&item.Status,
			&item.BookID,
			&item.Completed,
			&item.Evidence,
		); err != nil {
			return result, err
		}

		result.Entries = append(result.Entries, item)
	}

	if err := rows.Err(); err != nil {
		return result, err
	}

	if err := rows.Close(); err != nil {
		return result, err
	}

	return result, tx.Commit()
}
func ListCuratedOrders(db *sql.DB, universeID, search string, limit, offset int) (CuratedOrdersResult, error) {
	return ListCuratedOrdersForUser("", db, universeID, search, limit, offset)
}
func GetCuratedOrder(db *sql.DB, id int64, limit, offset int) (CuratedOrderDetail, error) {
	return GetCuratedOrderForUser("", db, id, limit, offset)
}
