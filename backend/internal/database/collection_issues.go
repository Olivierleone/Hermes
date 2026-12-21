package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strings"
)

// PrepareCollectionIssues materializes only sourced identities in a bounded
// page. It does not invent contents or modify existing metadata/progress.
func PrepareCollectionIssues(ctx context.Context, db *sql.DB, user, book string, offset int) ([]JourneyStep, error) {
	items, _, err := PrepareCollectionIssuesPage(ctx, db, user, book, offset)
	return items, err
}

// PrepareCollectionIssuesPage returns the sorted page and total sourced
// issue count from the same collection snapshot.
func PrepareCollectionIssuesPage(ctx context.Context, db *sql.DB, user, book string, offset int) ([]JourneyStep, int, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	if offset < 0 {
		return nil, 0, ErrJourneyInput
	}
	rows, err := tx.QueryContext(ctx, `SELECT ci.position,ci.reference_json FROM collected_edition_issues ci JOIN collected_editions ce ON ce.book_id=ci.book_id JOIN books b ON b.id=ci.book_id WHERE ci.book_id=? AND b.available=1 AND b.modified=ce.source_modified AND b.size=ce.source_size ORDER BY ci.position`, book)
	if err != nil {
		return nil, 0, err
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
		return nil, 0, err
	}

	total := len(items)
	items = collectionIssuePage(items, offset)

	for i := range items {
		s := &items[i]
		id, encoded, _, e := catalogIdentity(CBLImportEntry{Comic: s.Comic})
		if e != nil {
			return nil, 0, e
		}
		// Prefer the single exact documented identity when provider IDs distinguish it.
		var existing string
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT count(*),COALESCE(min(id),'') FROM issue_identities WHERE reference_json=?`, encoded).Scan(&count, &existing); err != nil {
			return nil, 0, err
		}
		if count == 1 {
			id = existing
		}
		if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO issue_identities(id,reference_json) VALUES(?,?)`, id, encoded); err != nil {
			return nil, 0, err
		}
		s.ID = id
		s.IssueID = id
		var completed bool
		err = tx.QueryRowContext(ctx, `SELECT completed FROM user_issue_progress WHERE user_id=? AND issue_id=?`, user, id).Scan(&completed)
		if err != nil && err != sql.ErrNoRows {
			return nil, 0, err
		}
		s.Completed = completed
	}
	if err = tx.Commit(); err != nil {
		return nil, 0, err
	}
	ids := make([]string, len(items))
	for i, s := range items {
		ids[i] = s.IssueID
	}
	editions, err := loadIssueEditions(ctx, db, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		items[i].Editions = editions[items[i].IssueID]
		if items[i].Editions == nil {
			items[i].Editions = []IssueEdition{}
		}
	}
	return items, total, nil
}

const collectionIssuePageSize = 48

// collectionIssuePage changes presentation order only.
// Original catalog positions and issue references remain intact.
func collectionIssuePage(items []JourneyStep, offset int) []JourneyStep {
	if offset < 0 || offset >= len(items) {
		return []JourneyStep{}
	}

	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]

		aSeries := strings.ToLower(strings.TrimSpace(a.Comic.Series))
		bSeries := strings.ToLower(strings.TrimSpace(b.Comic.Series))

		if aSeries != bSeries {
			return aSeries < bSeries
		}

		aAnnual := a.Comic.NumberKind == "annual"
		bAnnual := b.Comic.NumberKind == "annual"

		if aAnnual != bAnnual {
			return !aAnnual
		}

		if order := CompareIssueNumbers(a.Comic.Number, b.Comic.Number); order != 0 {
			return order < 0
		}

		return a.Position < b.Position
	})

	end := offset + collectionIssuePageSize
	if end > len(items) {
		end = len(items)
	}

	return items[offset:end]
}
