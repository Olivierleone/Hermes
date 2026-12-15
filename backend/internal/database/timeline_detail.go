package database

import "database/sql"

// TimelineDetail contains a reading timeline, its ordered
// entries and current reading progress.
type TimelineDetail struct {
	Connections []TimelineConnection `json:"connections"`
	ReadingTimeline
	Entries        []TimelineEntry `json:"entries"`
	EntryCount     int             `json:"entryCount"`
	CompletedCount int             `json:"completedCount"`
	MissingCount   int             `json:"missingCount"`
	NextEntryID    string          `json:"nextEntryId"`
}

// GetTimelineDetail retrieves ordered entries and current
// book information without opening any source archives.
func GetTimelineDetailForUser(userID string,
	db *sql.DB,
	timelineID string,
) (TimelineDetail, error) {
	result := TimelineDetail{
		Entries: make([]TimelineEntry, 0),
	}

	timeline, err := GetReadingTimeline(db, timelineID)
	if err != nil {
		return result, err
	}

	result.ReadingTimeline = timeline

	rows, err := db.Query(`
SELECT
    e.id,
    e.timeline_id,
    e.book_id,
    e.position,
    e.title,
    e.series_name,
    e.issue_number,
    e.publisher,
    e.publication_year,
    e.notes,
    e.optional,

    COALESCE(b.id, ''),
    COALESCE(`+bookDisplayTitle("b")+`, ''),
    COALESCE(b.relative_path, ''),
    COALESCE(b.format, ''),
    COALESCE(b.size, 0),
    COALESCE(b.modified, 0),
    COALESCE(b.page_count, 0),
    COALESCE(rp.current_page, 0),
    COALESCE(rp.completed, 0)

FROM reading_timeline_entries e

LEFT JOIN books b
    ON b.id = e.book_id
    AND b.available = 1

LEFT JOIN `+progressSource(userID)+` rp
    ON rp.book_id = b.id

WHERE e.timeline_id = ?

ORDER BY e.position, e.id
`, timelineID)

	if err != nil {
		return result, err
	}

	defer rows.Close()

	for rows.Next() {
		var entry TimelineEntry
		var book BookRecord

		if err := rows.Scan(
			&entry.ID,
			&entry.TimelineID,
			&entry.BookID,
			&entry.Position,
			&entry.Title,
			&entry.SeriesName,
			&entry.IssueNumber,
			&entry.Publisher,
			&entry.PublicationYear,
			&entry.Notes,
			&entry.Optional,
			&book.ID,
			&book.Title,
			&book.RelativePath,
			&book.Format,
			&book.Size,
			&book.Modified,
			&book.PageCount,
			&book.CurrentPage,
			&book.Completed,
		); err != nil {
			return result, err
		}

		entry.Missing = book.ID == ""

		if entry.Missing {
			result.MissingCount++
		} else {
			entry.Book = &book

			if book.Completed {
				result.CompletedCount++
			}
		}

		result.Entries = append(result.Entries, entry)
	}

	if err := rows.Err(); err != nil {
		return result, err
	}

	// Release the active rows before issuing another query
	// because Hermes uses a single SQLite connection.
	if err := rows.Close(); err != nil {
		return result, err
	}

	connections, err := ListTimelineConnections(
		db, timelineID,
	)

	if err != nil {
		return result, err
	}

	result.Connections = connections
	result.EntryCount = len(result.Entries)

	// Select the first unfinished required entry.
	// A missing required issue remains visible as the next
	// entry rather than silently skipping part of the story.
	for _, entry := range result.Entries {
		if entry.Optional {
			continue
		}

		if entry.Missing ||
			(entry.Book != nil && !entry.Book.Completed) {
			result.NextEntryID = entry.ID
			break
		}
	}

	return result, nil
}
func GetTimelineDetail(db *sql.DB, timelineID string) (TimelineDetail, error) {
	return GetTimelineDetailForUser("", db, timelineID)
}
