package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ErrTimelineOrderConflict indicates that the stored reading
// order changed after the client loaded it.
var ErrTimelineOrderConflict = errors.New("timeline order has changed")

// ErrInvalidTimelineOrder indicates that a proposed reading
// order is not a complete permutation of the existing entries.
var ErrInvalidTimelineOrder = errors.New("invalid timeline order")

// TimelineReorderInput contains the order originally loaded
// by the client and the desired replacement order.
type TimelineReorderInput struct {
	ExpectedEntryIDs []string `json:"expectedEntryIds"`
	EntryIDs         []string `json:"entryIds"`
}

// ValidateTimelineReorder checks identifiers and ensures that
// both orders contain the same unique set of entries.
func ValidateTimelineReorder(input TimelineReorderInput) error {
	if input.EntryIDs == nil ||
		input.ExpectedEntryIDs == nil ||
		len(input.EntryIDs) > 10000 ||
		len(input.EntryIDs) != len(input.ExpectedEntryIDs) {
		return ErrInvalidTimelineOrder
	}

	expected := make(map[string]bool, len(input.ExpectedEntryIDs))

	for _, id := range input.ExpectedEntryIDs {
		if !validTimelineEntryID(id) || expected[id] {
			return ErrInvalidTimelineOrder
		}
		expected[id] = true
	}

	for _, id := range input.EntryIDs {
		if !expected[id] {
			return ErrInvalidTimelineOrder
		}
		delete(expected, id)
	}

	return nil
}

// validTimelineEntryID validates the generated hexadecimal
// identifiers used by persistent timeline entries.
func validTimelineEntryID(id string) bool {
	if len(id) != 32 {
		return false
	}

	for _, ch := range id {
		if !((ch >= '0' && ch <= '9') ||
			(ch >= 'a' && ch <= 'f')) {
			return false
		}
	}

	return true
}

// UpdateTimelineEntry replaces editable entry information,
// optionally linking an available book or unlinking a book.
//
// Entry identity, position, relationships and global reading
// progress are preserved.
func UpdateTimelineEntry(
	db *sql.DB,
	timelineID, entryID string,
	input TimelineEntryInput,
) error {
	if err := ValidateTimelineEntryInput(input); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	var existingID string
	var previousBookID *string

	err = tx.QueryRow(`
SELECT id, book_id
FROM reading_timeline_entries
WHERE timeline_id = ?
  AND id = ?
`, timelineID, entryID).Scan(&existingID, &previousBookID)

	if err != nil {
		return err
	}

	title := strings.TrimSpace(input.Title)

	if input.BookID != nil {
		var bookTitle string

		err = tx.QueryRow(`
SELECT `+bookDisplayTitle("b")+`
FROM books b
WHERE b.id = ?
  AND b.available = 1
`, *input.BookID).Scan(&bookTitle)

		if err != nil {
			return err
		}

		if title == "" {
			title = strings.TrimSpace(bookTitle)
		}
	}

	if title == "" ||
		!utf8.ValidString(title) ||
		utf8.RuneCountInString(title) > 500 ||
		strings.ContainsRune(title, 0) {
		return fmt.Errorf("invalid entry title")
	}

	_, err = tx.Exec(`
UPDATE reading_timeline_entries
SET book_id = ?,
    title = ?,
    series_name = ?,
    issue_number = ?,
    publisher = ?,
    publication_year = ?,
    notes = ?,
    optional = ?
WHERE timeline_id = ?
  AND id = ?
`,
		input.BookID,
		title,
		strings.TrimSpace(input.SeriesName),
		strings.TrimSpace(input.IssueNumber),
		strings.TrimSpace(input.Publisher),
		input.PublicationYear,
		input.Notes,
		input.Optional,
		timelineID,
		entryID,
	)

	if err != nil {
		return err
	}

	if !sameCBLBookLink(previousBookID, input.BookID) {
		if err := protectCBLManualLink(tx, entryID); err != nil {
			return err
		}
	}

	if err := touchEditedTimeline(tx, timelineID); err != nil {
		return err
	}

	return tx.Commit()
}

// ReorderTimelineEntries atomically replaces entry positions
// while rejecting stale client orders and preserving identities.
func ReorderTimelineEntries(
	db *sql.DB,
	timelineID string,
	input TimelineReorderInput,
) error {
	if err := ValidateTimelineReorder(input); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	var existingID string

	err = tx.QueryRow(`
SELECT id
FROM reading_timelines
WHERE id = ?
`, timelineID).Scan(&existingID)

	if err != nil {
		return err
	}

	rows, err := tx.Query(`
SELECT id, position
FROM reading_timeline_entries
WHERE timeline_id = ?
ORDER BY position, id
`, timelineID)

	if err != nil {
		return err
	}

	defer rows.Close()

	current := make([]string, 0)
	var maxPosition int64 = -1

	for rows.Next() {
		var id string
		var position int64

		if err := rows.Scan(&id, &position); err != nil {
			return err
		}

		current = append(current, id)

		if position > maxPosition {
			maxPosition = position
		}
	}

	if err := rows.Err(); err != nil {
		return err
	}

	if err := rows.Close(); err != nil {
		return err
	}

	if len(current) != len(input.ExpectedEntryIDs) {
		return ErrTimelineOrderConflict
	}

	changed := false

	for i, id := range current {
		if id != input.ExpectedEntryIDs[i] {
			return ErrTimelineOrderConflict
		}

		if id != input.EntryIDs[i] {
			changed = true
		}
	}

	if !changed {
		return tx.Commit()
	}

	// Move existing positions into a temporary non-overlapping
	// range before assigning the final contiguous positions.
	// This preserves the UNIQUE(timeline_id, position) constraint.
	const maxInt64 = int64(^uint64(0) >> 1)

	if maxPosition > (maxInt64-1)/2 {
		return fmt.Errorf("timeline positions exceed safe range")
	}

	_, err = tx.Exec(`
UPDATE reading_timeline_entries
SET position = position + ?
WHERE timeline_id = ?
`, maxPosition+1, timelineID)

	if err != nil {
		return err
	}

	statement, err := tx.Prepare(`
UPDATE reading_timeline_entries
SET position = ?
WHERE timeline_id = ?
  AND id = ?
`)

	if err != nil {
		return err
	}

	defer statement.Close()

	for position, id := range input.EntryIDs {
		result, err := statement.Exec(
			position, timelineID, id,
		)

		if err != nil {
			return err
		}

		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}

		if affected != 1 {
			return ErrTimelineOrderConflict
		}
	}

	if err := touchEditedTimeline(tx, timelineID); err != nil {
		return err
	}

	return tx.Commit()
}

// touchEditedTimeline records a successful timeline mutation
// within the same transaction as the underlying changes.
func touchEditedTimeline(tx *sql.Tx, timelineID string) error {
	_, err := tx.Exec(`
UPDATE reading_timelines
SET updated_at = unixepoch()
WHERE id = ?
`, timelineID)

	return err
}
