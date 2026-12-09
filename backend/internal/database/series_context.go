package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

// BookSeriesContext represents provisional series identity,
// numbering information and metadata extraction warnings.
//
// Series dates are independent of individual publication dates.
type BookSeriesContext struct {
	BookID          string   `json:"bookId"`
	NumberKind      string   `json:"numberKind"`
	FolderName      string   `json:"folderName"`
	FolderPath      string   `json:"folderPath"`
	SeriesStartYear *int     `json:"seriesStartYear"`
	SeriesEndYear   *int     `json:"seriesEndYear"`
	RunVolume       *int     `json:"runVolume"`
	Warnings        []string `json:"warnings"`
}

// SaveMetadataWithContext atomically persists descriptive
// metadata and provisional series identification.
//
// Both records are committed together or rolled back together.
// Archive identity is validated by the metadata write.
func SaveMetadataWithContext(
	db *sql.DB,
	metadata BookMetadata,
	context BookSeriesContext,
) error {
	if metadata.BookID != context.BookID {
		return fmt.Errorf("metadata and context book IDs differ")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if err := saveBookMetadata(tx, metadata); err != nil {
		return err
	}

	if err := saveSeriesContext(
		tx, metadata, context,
	); err != nil {
		return err
	}

	return tx.Commit()
}

// saveSeriesContext persists series hints associated with
// the same source identity as the extracted metadata.
func saveSeriesContext(
	tx *sql.Tx,
	metadata BookMetadata,
	context BookSeriesContext,
) error {
	warnings := context.Warnings

	if warnings == nil {
		warnings = []string{}
	}

	encoded, err := json.Marshal(warnings)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
INSERT INTO book_series_context (
    book_id,
    number_kind,
    folder_name,
    folder_path,
    series_start_year,
    series_end_year,
    run_volume,
    warnings,
    source_modified,
    source_size
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)

ON CONFLICT(book_id) DO UPDATE SET
    number_kind = excluded.number_kind,
    folder_name = excluded.folder_name,
    folder_path = excluded.folder_path,
    series_start_year = excluded.series_start_year,
    series_end_year = excluded.series_end_year,
    run_volume = excluded.run_volume,
    warnings = excluded.warnings,
    source_modified = excluded.source_modified,
    source_size = excluded.source_size,
    updated_at = unixepoch()
`,
		context.BookID,
		context.NumberKind,
		context.FolderName,
		context.FolderPath,
		context.SeriesStartYear,
		context.SeriesEndYear,
		context.RunVolume,
		string(encoded),
		metadata.SourceModified,
		metadata.SourceSize,
	)

	return err
}

// GetBookSeriesContext retrieves current series context.
//
// Context associated with missing or modified archives
// is excluded until the metadata has been refreshed.
func GetBookSeriesContext(
	db *sql.DB,
	bookID string,
) (BookSeriesContext, error) {
	var context BookSeriesContext
	var warnings string

	err := db.QueryRow(`
SELECT
    c.book_id,
    c.number_kind,
    c.folder_name,
    c.folder_path,
    c.series_start_year,
    c.series_end_year,
    c.run_volume,
    c.warnings
FROM book_series_context c
JOIN book_metadata m ON m.book_id = c.book_id
JOIN books b ON b.id = c.book_id
WHERE c.book_id = ?
  AND b.available = 1
  AND c.source_modified = b.modified
  AND c.source_size = b.size
  AND m.source_modified = b.modified
  AND m.source_size = b.size
`, bookID).Scan(
		&context.BookID,
		&context.NumberKind,
		&context.FolderName,
		&context.FolderPath,
		&context.SeriesStartYear,
		&context.SeriesEndYear,
		&context.RunVolume,
		&warnings,
	)

	if err != nil {
		return context, err
	}

	if err := json.Unmarshal(
		[]byte(warnings),
		&context.Warnings,
	); err != nil {
		return context, err
	}

	return context, nil
}
