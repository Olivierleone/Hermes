package database

import (
	"database/sql"
	"fmt"
)

// saveReadingMetadata persists embedded reading-order
// information using the current metadata transaction.
//
// Stale archive identities are rejected.
func saveReadingMetadata(
	executor metadataExecutor,
	metadata BookMetadata,
) error {
	result, err := executor.Exec(`
INSERT INTO book_reading_metadata (
    book_id,
    alternate_series,
    alternate_number,
    alternate_count,
    story_arc_number,
    series_group,
    web_reference,
    source_modified,
    source_size
)
SELECT
    id, ?, ?, ?, ?, ?, ?, modified, size
FROM books
WHERE id = ?
  AND available = 1
  AND modified = ?
  AND size = ?

ON CONFLICT(book_id) DO UPDATE SET
    alternate_series = excluded.alternate_series,
    alternate_number = excluded.alternate_number,
    alternate_count = excluded.alternate_count,
    story_arc_number = excluded.story_arc_number,
    series_group = excluded.series_group,
    web_reference = excluded.web_reference,
    source_modified = excluded.source_modified,
    source_size = excluded.source_size,
    updated_at = unixepoch()
`,
		metadata.AlternateSeries,
		metadata.AlternateNumber,
		metadata.AlternateCount,
		metadata.StoryArcNumber,
		metadata.SeriesGroup,
		metadata.WebReference,
		metadata.BookID,
		metadata.SourceModified,
		metadata.SourceSize,
	)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return fmt.Errorf("reading metadata source is stale or unavailable")
	}

	return nil
}

// BookReadingMetadata contains current embedded reading
// order hints independently of confirmed timeline links.
type BookReadingMetadata struct {
	BookID          string `json:"bookId"`
	AlternateSeries string `json:"alternateSeries"`
	AlternateNumber string `json:"alternateNumber"`
	AlternateCount  *int   `json:"alternateCount"`
	StoryArcNumber  string `json:"storyArcNumber"`
	SeriesGroup     string `json:"seriesGroup"`
	WebReference    string `json:"webReference"`
}

// GetBookReadingMetadata retrieves reading-order hints
// belonging to the current available archive identity.
func GetBookReadingMetadata(
	db *sql.DB,
	bookID string,
) (BookReadingMetadata, error) {
	var metadata BookReadingMetadata

	err := db.QueryRow(`
SELECT
    r.book_id,
    r.alternate_series,
    r.alternate_number,
    r.alternate_count,
    r.story_arc_number,
    r.series_group,
    r.web_reference
FROM book_reading_metadata r

JOIN books b
    ON b.id = r.book_id

WHERE r.book_id = ?
  AND b.available = 1
  AND b.modified = r.source_modified
  AND b.size = r.source_size
`, bookID).Scan(
		&metadata.BookID,
		&metadata.AlternateSeries,
		&metadata.AlternateNumber,
		&metadata.AlternateCount,
		&metadata.StoryArcNumber,
		&metadata.SeriesGroup,
		&metadata.WebReference,
	)

	return metadata, err
}
