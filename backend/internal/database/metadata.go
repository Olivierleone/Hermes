package database

import (
	"database/sql"
	"fmt"
)

// MetadataSource identifies how book metadata was obtained.
type MetadataSource string

const (
	// MetadataSourceFilename represents filename-derived metadata.
	MetadataSourceFilename MetadataSource = "filename"

	// MetadataSourceComicInfo represents embedded ComicInfo.xml metadata.
	MetadataSourceComicInfo MetadataSource = "comicinfo"
)

// BookMetadata represents extracted descriptive information
// independently of archive identity and reading progress.
//
// Unknown numeric fields remain nil rather than using invented values.
type BookMetadata struct {
	BookID string `json:"bookId"`

	Title  string `json:"title"`
	Series string `json:"series"`
	Number string `json:"number"`
	Volume *int   `json:"volume"`

	Year  *int `json:"year"`
	Month *int `json:"month"`
	Day   *int `json:"day"`

	Publisher string `json:"publisher"`
	Imprint   string `json:"imprint"`

	Writer      string `json:"writer"`
	Penciller   string `json:"penciller"`
	Inker       string `json:"inker"`
	Colorist    string `json:"colorist"`
	Letterer    string `json:"letterer"`
	CoverArtist string `json:"coverArtist"`
	Editor      string `json:"editor"`

	Genre      string `json:"genre"`
	Summary    string `json:"summary"`
	Characters string `json:"characters"`
	Teams      string `json:"teams"`
	StoryArc   string `json:"storyArc"`

	AlternateSeries string `json:"alternateSeries"`
	AlternateNumber string `json:"alternateNumber"`
	AlternateCount  *int   `json:"alternateCount"`
	StoryArcNumber  string `json:"storyArcNumber"`
	SeriesGroup     string `json:"seriesGroup"`
	WebReference    string `json:"webReference"`

	Language  string `json:"language"`
	Manga     string `json:"manga"`
	AgeRating string `json:"ageRating"`

	Source         MetadataSource `json:"source"`
	SourceModified int64          `json:"-"`
	SourceSize     int64          `json:"-"`
	ExtractedAt    int64          `json:"extractedAt"`
}

// SaveBookMetadata inserts or refreshes extracted metadata.
//
// The source archive must still match the current available
// book identity. Stale extraction results are rejected.
func SaveBookMetadata(
	db *sql.DB,
	metadata BookMetadata,
) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if err := saveBookMetadata(tx, metadata); err != nil {
		return err
	}

	return tx.Commit()
}

// metadataExecutor allows metadata persistence to operate
// through either a database connection or a transaction.
type metadataExecutor interface {
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

// saveBookMetadata persists current metadata using the supplied
// executor, allowing atomic writes with related series context.
func saveBookMetadata(
	executor metadataExecutor,
	metadata BookMetadata,
) error {
	result, err := executor.Exec(`
INSERT INTO book_metadata (
    book_id, title, series, number, volume,
    year, month, day, publisher, imprint,
    writer, penciller, inker, colorist,
    letterer, cover_artist, editor,
    genre, summary, characters, teams,
    story_arc, language, manga, age_rating,
    source, source_modified, source_size
)
SELECT
    id, ?, ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, modified, size
FROM books
WHERE id = ?
  AND available = 1
  AND modified = ?
  AND size = ?

ON CONFLICT(book_id) DO UPDATE SET
    title = excluded.title,
    series = excluded.series,
    number = excluded.number,
    volume = excluded.volume,
    year = excluded.year,
    month = excluded.month,
    day = excluded.day,
    publisher = excluded.publisher,
    imprint = excluded.imprint,
    writer = excluded.writer,
    penciller = excluded.penciller,
    inker = excluded.inker,
    colorist = excluded.colorist,
    letterer = excluded.letterer,
    cover_artist = excluded.cover_artist,
    editor = excluded.editor,
    genre = excluded.genre,
    summary = excluded.summary,
    characters = excluded.characters,
    teams = excluded.teams,
    story_arc = excluded.story_arc,
    language = excluded.language,
    manga = excluded.manga,
    age_rating = excluded.age_rating,
    source = excluded.source,
    source_modified = excluded.source_modified,
    source_size = excluded.source_size,
    extracted_at = unixepoch()
`,
		metadata.Title,
		metadata.Series,
		metadata.Number,
		metadata.Volume,
		metadata.Year,
		metadata.Month,
		metadata.Day,
		metadata.Publisher,
		metadata.Imprint,
		metadata.Writer,
		metadata.Penciller,
		metadata.Inker,
		metadata.Colorist,
		metadata.Letterer,
		metadata.CoverArtist,
		metadata.Editor,
		metadata.Genre,
		metadata.Summary,
		metadata.Characters,
		metadata.Teams,
		metadata.StoryArc,
		metadata.Language,
		metadata.Manga,
		metadata.AgeRating,
		metadata.Source,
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
		return fmt.Errorf(
			"metadata source is stale or unavailable",
		)
	}

	if err := saveReadingMetadata(executor, metadata); err != nil {
		return err
	}

	return refreshBookUniverse(executor, metadata.BookID)
}

// GetBookMetadata retrieves current extracted metadata.
//
// Missing, unavailable or outdated metadata returns
// sql.ErrNoRows and can be scheduled for extraction.
func GetBookMetadata(
	db *sql.DB,
	bookID string,
) (BookMetadata, error) {
	var metadata BookMetadata

	err := db.QueryRow(`
SELECT
    m.book_id, m.title, m.series, m.number, m.volume,
    m.year, m.month, m.day, m.publisher, m.imprint,
    m.writer, m.penciller, m.inker, m.colorist,
    m.letterer, m.cover_artist, m.editor,
    m.genre, m.summary, m.characters, m.teams,
    m.story_arc, m.language, m.manga, m.age_rating,
    m.source, m.source_modified, m.source_size,
    m.extracted_at
FROM book_metadata m
JOIN books b ON b.id = m.book_id
WHERE m.book_id = ?
  AND b.available = 1
  AND b.modified = m.source_modified
  AND b.size = m.source_size
`, bookID).Scan(
		&metadata.BookID,
		&metadata.Title,
		&metadata.Series,
		&metadata.Number,
		&metadata.Volume,
		&metadata.Year,
		&metadata.Month,
		&metadata.Day,
		&metadata.Publisher,
		&metadata.Imprint,
		&metadata.Writer,
		&metadata.Penciller,
		&metadata.Inker,
		&metadata.Colorist,
		&metadata.Letterer,
		&metadata.CoverArtist,
		&metadata.Editor,
		&metadata.Genre,
		&metadata.Summary,
		&metadata.Characters,
		&metadata.Teams,
		&metadata.StoryArc,
		&metadata.Language,
		&metadata.Manga,
		&metadata.AgeRating,
		&metadata.Source,
		&metadata.SourceModified,
		&metadata.SourceSize,
		&metadata.ExtractedAt,
	)

	return metadata, err
}

// HasCurrentMetadata reports whether extracted metadata
// matches the current available source archive.
func HasCurrentMetadata(
	db *sql.DB,
	bookID string,
) (bool, error) {
	var exists bool

	err := db.QueryRow(`
SELECT EXISTS (
    SELECT 1
    FROM book_metadata m
    JOIN books b ON b.id = m.book_id
    WHERE m.book_id = ?
      AND b.available = 1
      AND b.modified = m.source_modified
      AND b.size = m.source_size
)
`, bookID).Scan(&exists)

	return exists, err
}
