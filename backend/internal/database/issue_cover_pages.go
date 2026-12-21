package database

import (
	"context"
	"database/sql"
)

type IssueCoverPageOverride struct {
	BookID    string `json:"bookId"`
	Segment   int    `json:"segment"`
	CoverPage int    `json:"coverPage"`
	Modified  int64  `json:"modified,string"`
	Size      int64  `json:"size"`
}

// SaveIssueCoverPage changes artwork independently of reading boundaries.
func SaveIssueCoverPage(
	ctx context.Context,
	db *sql.DB,
	issue string,
	cover IssueCoverPageOverride,
) error {
	if issue == "" || cover.BookID == "" ||
		cover.Segment < 1 || cover.Segment > 1000 ||
		cover.CoverPage < 1 {
		return ErrJourneyInput
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	all, err := loadIssueEditions(ctx, tx, []string{issue})
	editions := all[issue]
	if err != nil {
		return err
	}

	matched := false
	for _, edition := range editions {
		if edition.BookID == cover.BookID &&
			edition.Segment == cover.Segment &&
			edition.Modified == cover.Modified &&
			edition.Size == cover.Size &&
			edition.Status != "stale" {
			matched = true
			break
		}
	}

	if !matched {
		return ErrJourneyInput
	}

	var pages int
	var modified, size int64

	err = tx.QueryRowContext(ctx, `
        SELECT b.page_count,b.modified,b.size
        FROM books b
        JOIN libraries l ON l.id=b.library_id
        WHERE b.id=? AND b.available=1
        AND l.type='comics'
        AND lower(b.format) IN ('cbz','cbr')
    `, cover.BookID).Scan(&pages, &modified, &size)

	if err != nil {
		return err
	}

	if modified != cover.Modified ||
		size != cover.Size ||
		cover.CoverPage > pages {
		return ErrJourneyInput
	}

	var exists int
	err = tx.QueryRowContext(ctx, `
        SELECT EXISTS(
            SELECT 1 FROM issue_identities WHERE id=?
        )
    `, issue).Scan(&exists)

	if err != nil {
		return err
	}

	if exists != 1 {
		return ErrJourneyInput
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO issue_cover_page_overrides(
            issue_id,book_id,segment,cover_page,
            source_modified,source_size
        ) VALUES(?,?,?,?,?,?)
        ON CONFLICT(issue_id,book_id,segment)
        DO UPDATE SET
            cover_page=excluded.cover_page,
            source_modified=excluded.source_modified,
            source_size=excluded.source_size,
            updated_at=unixepoch()
    `, issue, cover.BookID, cover.Segment,
		cover.CoverPage, modified, size)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// applyIssueCoverPageOverrides overlays artwork without changing
// identity evidence, reading boundaries or verification status.
func applyIssueCoverPageOverrides(
	ctx context.Context,
	db issueEditionQuerier,
	editions map[string][]IssueEdition,
	marks string,
	args []any,
) error {
	rows, err := db.QueryContext(ctx, `
        SELECT o.issue_id,o.book_id,o.segment,o.cover_page,
               o.source_modified,o.source_size
        FROM issue_cover_page_overrides o
        JOIN books b ON b.id=o.book_id
        WHERE b.available=1
          AND b.modified=o.source_modified
          AND b.size=o.source_size
          AND o.cover_page BETWEEN 1 AND b.page_count
          AND o.issue_id IN (`+marks+`)
    `, args...)

	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var issue, book string
		var segment, page int
		var modified, size int64

		if err := rows.Scan(
			&issue, &book, &segment, &page,
			&modified, &size,
		); err != nil {
			return err
		}

		for i := range editions[issue] {
			e := &editions[issue][i]

			if e.BookID != book ||
				e.Segment != segment ||
				e.Modified != modified ||
				e.Size != size ||
				e.Status == "stale" {
				continue
			}

			selected := page
			e.CoverPage = &selected
			e.CoverEvidence = "manual"
		}
	}

	return rows.Err()
}
