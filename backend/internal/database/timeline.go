package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ReadingTimeline represents a persistent reading universe,
// crossover event or custom reading order.
type ReadingTimeline struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Publisher   string `json:"publisher"`
	Kind        string `json:"kind"`
	Source      string `json:"source"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// TimelineInput contains editable descriptive timeline fields.
type TimelineInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Publisher   string `json:"publisher"`
	Kind        string `json:"kind"`
}

// TimelineSummary includes reading and availability statistics
// without opening any source archives.
type TimelineSummary struct {
	ReadingTimeline
	EntryCount      int `json:"entryCount"`
	CompletedCount  int `json:"completedCount"`
	MissingCount    int `json:"missingCount"`
	ConnectionCount int `json:"connectionCount"`
}

// newTimelineID generates a cryptographically random identifier.
func newTimelineID() (string, error) {
	var value [16]byte

	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(value[:]), nil
}

// ValidateTimelineInput validates user-controlled timeline metadata.
func ValidateTimelineInput(input TimelineInput) error {
	name := strings.TrimSpace(input.Name)

	for _, value := range []string{
		input.Name, input.Description, input.Publisher,
	} {
		if strings.ContainsRune(value, 0) {
			return fmt.Errorf("invalid timeline text")
		}
	}

	if !utf8.ValidString(name) ||
		utf8.RuneCountInString(name) < 1 ||
		utf8.RuneCountInString(name) > 200 {
		return fmt.Errorf("invalid timeline name")
	}

	if !utf8.ValidString(input.Description) ||
		utf8.RuneCountInString(input.Description) > 10000 {
		return fmt.Errorf("invalid timeline description")
	}

	if !utf8.ValidString(input.Publisher) ||
		utf8.RuneCountInString(input.Publisher) > 200 {
		return fmt.Errorf("invalid timeline publisher")
	}

	switch input.Kind {
	case "custom", "story_arc", "crossover", "chronological":
	default:
		return fmt.Errorf("invalid timeline kind")
	}

	return nil
}

// CreateReadingTimeline creates a manually defined reading timeline.
func CreateReadingTimeline(
	db *sql.DB,
	input TimelineInput,
) (ReadingTimeline, error) {
	if err := ValidateTimelineInput(input); err != nil {
		return ReadingTimeline{}, err
	}

	id, err := newTimelineID()
	if err != nil {
		return ReadingTimeline{}, err
	}

	_, err = db.Exec(`
INSERT INTO reading_timelines (
    id, name, description, publisher, kind, source
)
VALUES (?, ?, ?, ?, ?, 'manual')
`,
		id,
		strings.TrimSpace(input.Name),
		strings.TrimSpace(input.Description),
		strings.TrimSpace(input.Publisher),
		input.Kind,
	)

	if err != nil {
		return ReadingTimeline{}, err
	}

	return GetReadingTimeline(db, id)
}

// GetReadingTimeline retrieves one persistent timeline.
func GetReadingTimeline(
	db *sql.DB,
	id string,
) (ReadingTimeline, error) {
	var timeline ReadingTimeline

	err := db.QueryRow(`
SELECT
    id, name, description, publisher,
    kind, source, created_at, updated_at
FROM reading_timelines
WHERE id = ?
`, id).Scan(
		&timeline.ID,
		&timeline.Name,
		&timeline.Description,
		&timeline.Publisher,
		&timeline.Kind,
		&timeline.Source,
		&timeline.CreatedAt,
		&timeline.UpdatedAt,
	)

	return timeline, err
}

// UpdateReadingTimeline updates descriptive fields without
// modifying entry identities, connections or reading progress.
func UpdateReadingTimeline(
	db *sql.DB,
	id string,
	input TimelineInput,
) (ReadingTimeline, error) {
	if err := ValidateTimelineInput(input); err != nil {
		return ReadingTimeline{}, err
	}

	result, err := db.Exec(`
UPDATE reading_timelines
SET name = ?,
    description = ?,
    publisher = ?,
    kind = ?,
    updated_at = unixepoch()
WHERE id = ?
`,
		strings.TrimSpace(input.Name),
		strings.TrimSpace(input.Description),
		strings.TrimSpace(input.Publisher),
		input.Kind,
		id,
	)

	if err != nil {
		return ReadingTimeline{}, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return ReadingTimeline{}, err
	}

	if affected != 1 {
		return ReadingTimeline{}, sql.ErrNoRows
	}

	return GetReadingTimeline(db, id)
}

// DeleteReadingTimeline removes a timeline and its relationships.
// Source books and global reading progress remain untouched.
func DeleteReadingTimeline(db *sql.DB, id string) error {
	result, err := db.Exec(`
DELETE FROM reading_timelines WHERE id = ?
`, id)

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

	return nil
}

// ListReadingTimelines retrieves timeline summaries with
// bounded pagination and current reading statistics.
func ListReadingTimelinesForUser(userID string,
	db *sql.DB,
	limit, offset int,
) ([]TimelineSummary, error) {
	if limit < 1 {
		limit = 100
	}

	if limit > 500 {
		limit = 500
	}

	if offset < 0 {
		offset = 0
	}

	rows, err := db.Query(`
SELECT
    t.id, t.name, t.description, t.publisher,
    t.kind, t.source, t.created_at, t.updated_at,

    COUNT(e.id),

    COALESCE(SUM(
        CASE WHEN b.available = 1
             AND rp.completed = 1
        THEN 1 ELSE 0 END
    ), 0),

    COALESCE(SUM(
        CASE WHEN e.id IS NOT NULL
             AND (b.id IS NULL OR b.available = 0)
        THEN 1 ELSE 0 END
    ), 0),

    (
        SELECT COUNT(*)
        FROM reading_timeline_connections c
        WHERE c.timeline_id = t.id
    )

FROM reading_timelines t

LEFT JOIN reading_timeline_entries e
    ON e.timeline_id = t.id

LEFT JOIN books b
    ON b.id = e.book_id

LEFT JOIN `+progressSource(userID)+` rp
    ON rp.book_id = b.id

GROUP BY t.id

ORDER BY t.name COLLATE NOCASE, t.id

LIMIT ? OFFSET ?
`, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	timelines := make([]TimelineSummary, 0)

	for rows.Next() {
		var timeline TimelineSummary

		if err := rows.Scan(
			&timeline.ID,
			&timeline.Name,
			&timeline.Description,
			&timeline.Publisher,
			&timeline.Kind,
			&timeline.Source,
			&timeline.CreatedAt,
			&timeline.UpdatedAt,
			&timeline.EntryCount,
			&timeline.CompletedCount,
			&timeline.MissingCount,
			&timeline.ConnectionCount,
		); err != nil {
			return nil, err
		}

		timelines = append(timelines, timeline)
	}

	return timelines, rows.Err()
}
func ListReadingTimelines(db *sql.DB, limit, offset int) ([]TimelineSummary, error) {
	return ListReadingTimelinesForUser("", db, limit, offset)
}
