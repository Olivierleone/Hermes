package database

import (
	"database/sql"
	"fmt"
	"strings"
	"unicode/utf8"
)

// TimelineEntry represents a book or missing issue within
// an explicitly ordered reading timeline.
type TimelineEntry struct {
	ID              string      `json:"id"`
	TimelineID      string      `json:"timelineId"`
	BookID          *string     `json:"bookId"`
	Position        int         `json:"position"`
	Title           string      `json:"title"`
	SeriesName      string      `json:"seriesName"`
	IssueNumber     string      `json:"issueNumber"`
	Publisher       string      `json:"publisher"`
	PublicationYear *int        `json:"publicationYear"`
	Notes           string      `json:"notes"`
	Optional        bool        `json:"optional"`
	Missing         bool        `json:"missing"`
	Book            *BookRecord `json:"book"`
}

// TimelineEntryInput contains editable timeline entry fields.
type TimelineEntryInput struct {
	BookID          *string `json:"bookId"`
	Title           string  `json:"title"`
	SeriesName      string  `json:"seriesName"`
	IssueNumber     string  `json:"issueNumber"`
	Publisher       string  `json:"publisher"`
	PublicationYear *int    `json:"publicationYear"`
	Notes           string  `json:"notes"`
	Optional        bool    `json:"optional"`
}

// ValidateTimelineEntryInput validates descriptive entry
// fields before writing them to persistent storage.
func ValidateTimelineEntryInput(input TimelineEntryInput) error {
	fields := []struct {
		value string
		limit int
	}{
		{input.Title, 500},
		{input.SeriesName, 500},
		{input.IssueNumber, 100},
		{input.Publisher, 200},
		{input.Notes, 10000},
	}

	for _, field := range fields {
		if !utf8.ValidString(field.value) ||
			utf8.RuneCountInString(field.value) > field.limit ||
			strings.ContainsRune(field.value, 0) {
			return fmt.Errorf("invalid timeline entry text")
		}
	}

	if input.BookID != nil && *input.BookID == "" {
		return fmt.Errorf("invalid book identifier")
	}

	if input.BookID == nil &&
		strings.TrimSpace(input.Title) == "" {
		return fmt.Errorf("missing issue requires a title")
	}

	if input.PublicationYear != nil &&
		(*input.PublicationYear < 1 ||
			*input.PublicationYear > 9999) {
		return fmt.Errorf("invalid publication year")
	}

	return nil
}

// AddTimelineEntry appends an available book or a missing
// issue to an existing reading timeline.
func AddTimelineEntry(
	db *sql.DB,
	timelineID string,
	input TimelineEntryInput,
) (string, error) {
	if err := ValidateTimelineEntryInput(input); err != nil {
		return "", err
	}

	id, err := newTimelineID()
	if err != nil {
		return "", err
	}

	tx, err := db.Begin()
	if err != nil {
		return "", err
	}

	defer tx.Rollback()

	var exists bool

	err = tx.QueryRow(`
SELECT EXISTS (
    SELECT 1 FROM reading_timelines WHERE id = ?
)
`, timelineID).Scan(&exists)

	if err != nil {
		return "", err
	}

	if !exists {
		return "", sql.ErrNoRows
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
			return "", err
		}

		if title == "" {
			title = bookTitle
		}
	}

	if strings.TrimSpace(title) == "" ||
		utf8.RuneCountInString(title) > 500 ||
		strings.ContainsRune(title, 0) {
		return "", fmt.Errorf("invalid entry title")
	}

	var position int

	err = tx.QueryRow(`
SELECT COALESCE(MAX(position), -1) + 1
FROM reading_timeline_entries
WHERE timeline_id = ?
`, timelineID).Scan(&position)

	if err != nil {
		return "", err
	}

	var count int

	err = tx.QueryRow(`
SELECT COUNT(*)
FROM reading_timeline_entries
WHERE timeline_id = ?
`, timelineID).Scan(&count)

	if err != nil {
		return "", err
	}

	if count >= 10000 {
		return "", fmt.Errorf("timeline entry limit reached")
	}

	_, err = tx.Exec(`
INSERT INTO reading_timeline_entries (
    id, timeline_id, book_id, position,
    title, series_name, issue_number,
    publisher, publication_year, notes, optional
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
		id,
		timelineID,
		input.BookID,
		position,
		title,
		strings.TrimSpace(input.SeriesName),
		strings.TrimSpace(input.IssueNumber),
		strings.TrimSpace(input.Publisher),
		input.PublicationYear,
		input.Notes,
		input.Optional,
	)

	if err != nil {
		return "", err
	}

	_, err = tx.Exec(`
UPDATE reading_timelines
SET updated_at = unixepoch()
WHERE id = ?
`, timelineID)

	if err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return id, nil
}

// RemoveTimelineEntry removes an entry and its connections
// without modifying the corresponding book or its progress.
func RemoveTimelineEntry(
	db *sql.DB,
	timelineID, entryID string,
) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	result, err := tx.Exec(`
DELETE FROM reading_timeline_entries
WHERE id = ?
  AND timeline_id = ?
`, entryID, timelineID)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return sql.ErrNoRows
	}

	_, err = tx.Exec(`
UPDATE reading_timelines
SET updated_at = unixepoch()
WHERE id = ?
`, timelineID)

	if err != nil {
		return err
	}

	return tx.Commit()
}
