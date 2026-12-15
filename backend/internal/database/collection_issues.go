package database

import (
	"context"
	"database/sql"
	"encoding/json"
)

// PrepareCollectionIssues materializes only sourced identities in a bounded
// page. It does not invent contents or modify existing metadata/progress.
func PrepareCollectionIssues(ctx context.Context, db *sql.DB, user, book string, offset int) ([]JourneyStep, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT ci.position,ci.reference_json FROM collected_edition_issues ci JOIN collected_editions ce ON ce.book_id=ci.book_id JOIN books b ON b.id=ci.book_id WHERE ci.book_id=? AND b.available=1 AND b.modified=ce.source_modified AND b.size=ce.source_size ORDER BY ci.position LIMIT 48 OFFSET ?`, book, offset)
	if err != nil {
		return nil, err
	}
	items := []JourneyStep{}
	for rows.Next() {
		var s JourneyStep
		var encoded string
		if err = rows.Scan(&s.Position, &encoded); err != nil {
			break
		}
		if err = json.Unmarshal([]byte(encoded), &s.Comic); err != nil {
			break
		}
		items = append(items, s)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range items {
		s := &items[i]
		id, encoded, _, e := catalogIdentity(CBLImportEntry{Comic: s.Comic})
		if e != nil {
			return nil, e
		}
		// Prefer the single exact documented identity when provider IDs distinguish it.
		var existing string
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT count(*),COALESCE(min(id),'') FROM issue_identities WHERE reference_json=?`, encoded).Scan(&count, &existing); err != nil {
			return nil, err
		}
		if count == 1 {
			id = existing
		}
		if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO issue_identities(id,reference_json) VALUES(?,?)`, id, encoded); err != nil {
			return nil, err
		}
		s.ID = id
		s.IssueID = id
		var completed bool
		err = tx.QueryRowContext(ctx, `SELECT completed FROM user_issue_progress WHERE user_id=? AND issue_id=?`, user, id).Scan(&completed)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		s.Completed = completed
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	ids := make([]string, len(items))
	for i, s := range items {
		ids[i] = s.IssueID
	}
	editions, err := loadIssueEditions(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Editions = editions[items[i].IssueID]
		if items[i].Editions == nil {
			items[i].Editions = []IssueEdition{}
		}
	}
	return items, nil
}
