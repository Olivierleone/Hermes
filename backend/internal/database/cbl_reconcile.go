package database

import (
	"database/sql"
	"encoding/json"
)

// migrateCBLReconciliation stores explicit manual link
// corrections separately from automatically matched references.
func migrateCBLReconciliation(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS cbl_manual_links (
    entry_id TEXT PRIMARY KEY,
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(entry_id)
        REFERENCES cbl_import_entries(entry_id)
        ON DELETE CASCADE
);
`)

	return err
}

// markChronologyMatchingDirty schedules matching through
// the existing catalogue reconciliation mechanism.
func markChronologyMatchingDirty(tx *sql.Tx) error {
	_, err := tx.Exec(`
UPDATE chronology_matching_state
SET dirty = 1
WHERE id = 1 AND dirty = 0
`)

	return err
}

// sameCBLBookLink compares optional local comic identities.
func sameCBLBookLink(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

// protectCBLManualLink prevents future automatic matching
// from replacing an explicitly changed comic link.
func protectCBLManualLink(
	tx *sql.Tx,
	entryID string,
) error {
	_, err := tx.Exec(`
INSERT INTO cbl_manual_links (entry_id)
SELECT entry_id
FROM cbl_import_entries
WHERE entry_id = ?

ON CONFLICT(entry_id) DO UPDATE SET
    updated_at = unixepoch()
`, entryID)

	return err
}

// cblReconcileTask contains one imported entry and its
// immutable original comic reference.
type cblReconcileTask struct {
	ID        string
	Reference ComicReference
}

// reconcileCBLMatches updates automatic comic links without
// altering reading order, titles, notes or global progress.
//
// The caller owns the catalogue reconciliation transaction.
func reconcileCBLMatches(tx *sql.Tx) error {
	rows, err := tx.Query(`
SELECT
    imported.entry_id,
    imported.reference_json

FROM cbl_import_entries imported

LEFT JOIN cbl_manual_links manual
    ON manual.entry_id = imported.entry_id

WHERE manual.entry_id IS NULL

ORDER BY imported.entry_id
`)

	if err != nil {
		return err
	}

	defer rows.Close()

	tasks := make([]cblReconcileTask, 0)

	for rows.Next() {
		var task cblReconcileTask
		var reference string

		if err := rows.Scan(
			&task.ID,
			&reference,
		); err != nil {
			return err
		}

		if err := json.Unmarshal(
			[]byte(reference),
			&task.Reference,
		); err != nil {
			return err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	if err := rows.Close(); err != nil {
		return err
	}

	if len(tasks) == 0 {
		return nil
	}

	candidates, err := loadComicMatchCandidates(tx)

	if err != nil {
		return err
	}

	index := indexChronologyCandidates(candidates)

	update, err := tx.Prepare(`
UPDATE reading_timeline_entries
SET book_id = ?
WHERE id = ?
  AND book_id IS NOT ?
`)

	if err != nil {
		return err
	}

	defer update.Close()

	status, err := tx.Prepare(`
UPDATE cbl_import_entries
SET match_status = ?,
    match_evidence = ?,
    candidate_count = ?
WHERE entry_id = ?
`)

	if err != nil {
		return err
	}

	defer status.Close()

	for _, task := range tasks {
		reference := task.Reference

		match, evidence := matchCBLComic(
			reference,
			index[chronologyCandidateKey(
				reference.Series,
				reference.Number,
			)],
		)

		var bookID any

		if match.Status == "matched" {
			bookID = match.BookID
		}

		if _, err := update.Exec(
			bookID, task.ID, bookID,
		); err != nil {
			return err
		}

		if _, err := status.Exec(
			match.Status,
			evidence,
			len(match.Candidates),
			task.ID,
		); err != nil {
			return err
		}
	}

	return nil
}
