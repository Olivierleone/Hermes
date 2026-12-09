// Package metadata extracts and normalizes descriptive book
// information without modifying the original media archives.
package metadata

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"hermes/internal/archive"
	"hermes/internal/database"
)

// comicInfo represents supported fields from embedded
// ComicInfo.xml documents.
//
// Numeric values are initially decoded as strings so malformed
// or unknown values do not invalidate otherwise useful metadata.
type comicInfo struct {
	XMLName xml.Name `xml:"ComicInfo"`

	Title  string `xml:"Title"`
	Series string `xml:"Series"`
	Number string `xml:"Number"`
	Volume string `xml:"Volume"`

	Year  string `xml:"Year"`
	Month string `xml:"Month"`
	Day   string `xml:"Day"`

	Publisher string `xml:"Publisher"`
	Imprint   string `xml:"Imprint"`

	Writer      string `xml:"Writer"`
	Penciller   string `xml:"Penciller"`
	Inker       string `xml:"Inker"`
	Colorist    string `xml:"Colorist"`
	Letterer    string `xml:"Letterer"`
	CoverArtist string `xml:"CoverArtist"`
	Editor      string `xml:"Editor"`

	Genre      string `xml:"Genre"`
	Summary    string `xml:"Summary"`
	Characters string `xml:"Characters"`
	Teams      string `xml:"Teams"`
	StoryArc   string `xml:"StoryArc"`

	AlternateSeries string `xml:"AlternateSeries"`
	AlternateNumber string `xml:"AlternateNumber"`
	AlternateCount  string `xml:"AlternateCount"`
	StoryArcNumber  string `xml:"StoryArcNumber"`
	SeriesGroup     string `xml:"SeriesGroup"`
	WebReference    string `xml:"Web"`

	Language  string `xml:"LanguageISO"`
	Manga     string `xml:"Manga"`
	AgeRating string `xml:"AgeRating"`
}

// parseOptionalNumber converts a numeric metadata field
// into an optional integer within the supplied range.
//
// Unknown, malformed and out-of-range values remain nil.
func parseOptionalNumber(
	value string,
	minimum int,
	maximum int,
) *int {
	number, err := strconv.Atoi(
		strings.TrimSpace(value),
	)

	if err != nil ||
		number < minimum ||
		number > maximum {
		return nil
	}

	return &number
}

// ParseComicInfo converts embedded ComicInfo.xml into
// the normalized Hermes metadata model.
//
// Archive identity is supplied separately by the extraction
// service before metadata is persisted.
func ParseComicInfo(
	data []byte,
) (database.BookMetadata, error) {
	var result database.BookMetadata

	if len(data) > archive.MaxComicInfoSize {
		return result, archive.ErrComicInfoTooLarge
	}

	var info comicInfo

	if err := xml.Unmarshal(data, &info); err != nil {
		return result, fmt.Errorf(
			"parse ComicInfo.xml: %w", err,
		)
	}

	trim := strings.TrimSpace

	result = database.BookMetadata{
		Title:  trim(info.Title),
		Series: trim(info.Series),
		Number: trim(info.Number),
		Volume: parseOptionalNumber(info.Volume, 0, 999999),

		Year:  parseOptionalNumber(info.Year, 1, 9999),
		Month: parseOptionalNumber(info.Month, 1, 12),
		Day:   parseOptionalNumber(info.Day, 1, 31),

		Publisher: trim(info.Publisher),
		Imprint:   trim(info.Imprint),

		Writer:      trim(info.Writer),
		Penciller:   trim(info.Penciller),
		Inker:       trim(info.Inker),
		Colorist:    trim(info.Colorist),
		Letterer:    trim(info.Letterer),
		CoverArtist: trim(info.CoverArtist),
		Editor:      trim(info.Editor),

		Genre:      trim(info.Genre),
		Summary:    trim(info.Summary),
		Characters: trim(info.Characters),
		Teams:      trim(info.Teams),
		StoryArc:   trim(info.StoryArc),

		AlternateSeries: trim(info.AlternateSeries),
		AlternateNumber: trim(info.AlternateNumber),
		AlternateCount: parseOptionalNumber(
			info.AlternateCount, 1, 100000,
		),
		StoryArcNumber: trim(info.StoryArcNumber),
		SeriesGroup:    trim(info.SeriesGroup),
		WebReference:   trim(info.WebReference),

		Language:  trim(info.Language),
		Manga:     trim(info.Manga),
		AgeRating: trim(info.AgeRating),

		Source: database.MetadataSourceComicInfo,
	}

	return result, nil
}
