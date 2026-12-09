package database

import (
	"database/sql"
	"fmt"
	"strings"
)

// MetadataOverrides contains manually corrected book fields.
// Nil values inherit automatically extracted metadata.
type MetadataOverrides struct {
	BookID      string  `json:"bookId"`
	Title       *string `json:"title"`
	Series      *string `json:"series"`
	Number      *string `json:"number"`
	NumberKind  *string `json:"numberKind"`
	Volume      *int    `json:"volume"`
	Year        *int    `json:"year"`
	Publisher   *string `json:"publisher"`
	Imprint     *string `json:"imprint"`
	Writer      *string `json:"writer"`
	Penciller   *string `json:"penciller"`
	Inker       *string `json:"inker"`
	Colorist    *string `json:"colorist"`
	Letterer    *string `json:"letterer"`
	CoverArtist *string `json:"coverArtist"`
	Editor      *string `json:"editor"`
	Genre       *string `json:"genre"`
	Summary     *string `json:"summary"`
	Characters  *string `json:"characters"`
	Teams       *string `json:"teams"`
	StoryArc    *string `json:"storyArc"`
	Language    *string `json:"language"`
	Manga       *string `json:"manga"`
	AgeRating   *string `json:"ageRating"`
}

// ValidateMetadataOverrides rejects invalid manual metadata.
func ValidateMetadataOverrides(o MetadataOverrides) error {
	if strings.TrimSpace(o.BookID) == "" {
		return fmt.Errorf("book ID is required")
	}

	if o.Title != nil && strings.TrimSpace(*o.Title) == "" {
		return fmt.Errorf("title cannot be empty")
	}

	if o.Year != nil && (*o.Year < 1 || *o.Year > 9999) {
		return fmt.Errorf("invalid publication year")
	}

	if o.Volume != nil && (*o.Volume < 0 || *o.Volume > 999999) {
		return fmt.Errorf("invalid volume")
	}

	if o.NumberKind != nil {
		switch *o.NumberKind {
		case "", "issue", "volume", "chapter", "annual":
		default:
			return fmt.Errorf("invalid numbering type")
		}
	}

	return nil
}

// SaveMetadataOverrides replaces the manual correction
// record without altering automatically extracted metadata.
//
// Nil fields reset individual corrections to inherited values.
func SaveMetadataOverrides(
	db *sql.DB,
	o MetadataOverrides,
) error {
	if err := ValidateMetadataOverrides(o); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	result, err := tx.Exec(`
INSERT INTO book_metadata_overrides (
    book_id, title, series, number, number_kind,
    volume, year, publisher, imprint,
    writer, penciller, inker, colorist,
    letterer, cover_artist, editor,
    genre, summary, characters, teams,
    story_arc, language, manga, age_rating
)
SELECT id, ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
FROM books
WHERE id = ? AND available = 1
ON CONFLICT(book_id) DO UPDATE SET
    title = excluded.title,
    series = excluded.series,
    number = excluded.number,
    number_kind = excluded.number_kind,
    volume = excluded.volume,
    year = excluded.year,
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
    updated_at = unixepoch()
`,
		o.Title, o.Series, o.Number, o.NumberKind,
		o.Volume, o.Year, o.Publisher, o.Imprint,
		o.Writer, o.Penciller, o.Inker, o.Colorist,
		o.Letterer, o.CoverArtist, o.Editor,
		o.Genre, o.Summary, o.Characters, o.Teams,
		o.StoryArc, o.Language, o.Manga, o.AgeRating,
		o.BookID,
	)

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

	if err := refreshBookUniverse(tx, o.BookID); err != nil {
		return err
	}

	return tx.Commit()
}

// GetMetadataOverrides retrieves saved manual corrections.
func GetMetadataOverrides(
	db *sql.DB,
	bookID string,
) (MetadataOverrides, error) {
	o := MetadataOverrides{BookID: bookID}

	err := db.QueryRow(`
SELECT
    title, series, number, number_kind,
    volume, year, publisher, imprint,
    writer, penciller, inker, colorist,
    letterer, cover_artist, editor,
    genre, summary, characters, teams,
    story_arc, language, manga, age_rating
FROM book_metadata_overrides
WHERE book_id = ?
`, bookID).Scan(
		&o.Title, &o.Series, &o.Number, &o.NumberKind,
		&o.Volume, &o.Year, &o.Publisher, &o.Imprint,
		&o.Writer, &o.Penciller, &o.Inker, &o.Colorist,
		&o.Letterer, &o.CoverArtist, &o.Editor,
		&o.Genre, &o.Summary, &o.Characters, &o.Teams,
		&o.StoryArc, &o.Language, &o.Manga, &o.AgeRating,
	)

	return o, err
}

// ResetMetadataOverrides removes manual corrections without
// deleting extracted metadata or reading progress.
func ResetMetadataOverrides(
	db *sql.DB,
	bookID string,
) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
DELETE FROM book_metadata_overrides
WHERE book_id = ?
`, bookID)

	if err != nil {
		return err
	}

	if err := refreshBookUniverse(tx, bookID); err != nil {
		return err
	}

	return tx.Commit()
}
