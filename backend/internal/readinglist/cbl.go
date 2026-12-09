package readinglist

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"hermes/internal/database"
)

// MaxCBLBytes limits the size of a reading-list document.
const MaxCBLBytes = 16 * 1024 * 1024

// MaxCBLEntries limits the number of imported reading positions.
const MaxCBLEntries = 10000

// CBLDatabaseReference preserves an external comic identity.
// External identifiers are not assumed to exist locally.
type CBLDatabaseReference struct {
	Name     string `xml:"Name,attr" json:"name"`
	SeriesID string `xml:"Series,attr" json:"seriesId"`
	IssueID  string `xml:"Issue,attr" json:"issueId"`
}

// CBLEntry represents one ordered comic reference.
type CBLEntry struct {
	Position  int                     `json:"position"`
	Comic     database.ComicReference `json:"comic"`
	Databases []CBLDatabaseReference  `json:"databases"`
	RawVolume string                  `json:"rawVolume"`
	RawYear   string                  `json:"rawYear"`
}

// CBLReadingList preserves a curated reading sequence.
// Publication information does not imply fictional dates.
type CBLReadingList struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	StartYear   *int       `json:"startYear"`
	Entries     []CBLEntry `json:"entries"`
}

// cblBookXML describes the supported ComicRack book attributes.
type cblBookXML struct {
	Series    string                 `xml:"Series,attr"`
	Number    string                 `xml:"Number,attr"`
	Volume    string                 `xml:"Volume,attr"`
	Year      string                 `xml:"Year,attr"`
	Publisher string                 `xml:"Publisher,attr"`
	Databases []CBLDatabaseReference `xml:"Database"`
}

// cblDocumentXML contains the standard static list structure.
type cblDocumentXML struct {
	XMLName     xml.Name     `xml:"ReadingList"`
	Name        string       `xml:"Name"`
	Description string       `xml:"Description"`
	StartYear   string       `xml:"StartYear"`
	Books       []cblBookXML `xml:"Books>Book"`
}

// validCBLText checks bounded XML text values.
func validCBLText(
	value string,
	maximum int,
	required bool,
) bool {
	return utf8.ValidString(value) &&
		!strings.ContainsRune(value, 0) &&
		utf8.RuneCountInString(value) <= maximum &&
		(!required || strings.TrimSpace(value) != "")
}

// parseCBLYear accepts conventional publication years.
func parseCBLYear(value string) *int {
	value = strings.TrimSpace(value)

	if len(value) != 4 {
		return nil
	}

	year, err := strconv.Atoi(value)

	if err != nil || year < 1000 || year > 9999 {
		return nil
	}

	return &year
}

// parseCBLVolume distinguishes common start-year values
// from explicit small numeric volume identifiers.
//
// The original value is always preserved for review.
func parseCBLVolume(value string) (*int, *int) {
	value = strings.TrimSpace(value)

	if year := parseCBLYear(value); year != nil {
		return year, nil
	}

	number, err := strconv.Atoi(value)

	if err != nil || number < 1 || number > 999 {
		return nil, nil
	}

	return nil, &number
}

// validateCBLXML rejects document directives, excessive
// nesting and oversized reading lists before decoding.
//
// XML entities are not resolved through external resources.
func validateCBLXML(data []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true

	depth := 0
	roots := 0
	books := 0

	for {
		token, err := decoder.Token()

		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("invalid CBL XML: %w", err)
		}

		switch value := token.(type) {
		case xml.Directive:
			return fmt.Errorf("CBL XML directives are prohibited")

		case xml.ProcInst:
			if value.Target != "xml" || roots != 0 {
				return fmt.Errorf("unsupported XML instruction")
			}

		case xml.StartElement:
			if depth == 0 {
				roots++

				if roots != 1 ||
					value.Name.Local != "ReadingList" {
					return fmt.Errorf("invalid CBL root")
				}
			}

			depth++

			if depth > 32 {
				return fmt.Errorf("CBL nesting limit exceeded")
			}

			if value.Name.Local == "Book" {
				books++

				if books > MaxCBLEntries {
					return fmt.Errorf("CBL entry limit exceeded")
				}
			}

		case xml.EndElement:
			depth--

		case xml.CharData:
			if depth == 0 &&
				strings.TrimSpace(string(value)) != "" {
				return fmt.Errorf("unexpected text outside CBL root")
			}
		}
	}

	if roots != 1 || depth != 0 {
		return fmt.Errorf("incomplete CBL document")
	}

	return nil
}

// ParseCBL validates and decodes a static ComicRack reading
// list while preserving its original issue sequence.
//
// No network requests, archive modifications or database
// writes are performed by this function.
func ParseCBL(reader io.Reader) (CBLReadingList, error) {
	var result CBLReadingList

	data, err := io.ReadAll(
		io.LimitReader(reader, MaxCBLBytes+1),
	)

	if err != nil {
		return result, err
	}

	if len(data) > MaxCBLBytes {
		return result, fmt.Errorf("CBL file too large")
	}

	data = bytes.TrimPrefix(
		data, []byte{0xef, 0xbb, 0xbf},
	)

	if err := validateCBLXML(data); err != nil {
		return result, err
	}

	var document cblDocumentXML

	if err := xml.Unmarshal(data, &document); err != nil {
		return result, err
	}

	if !validCBLText(document.Name, 200, true) ||
		!validCBLText(document.Description, 10000, false) ||
		len(document.Books) == 0 ||
		len(document.Books) > MaxCBLEntries {
		return result, fmt.Errorf("invalid static reading list")
	}

	result = CBLReadingList{
		Name:        strings.TrimSpace(document.Name),
		Description: strings.TrimSpace(document.Description),
		StartYear:   parseCBLYear(document.StartYear),
		Entries:     make([]CBLEntry, 0, len(document.Books)),
	}

	for position, book := range document.Books {
		if !validCBLText(book.Series, 500, true) ||
			!validCBLText(book.Number, 100, false) ||
			!validCBLText(book.Publisher, 200, false) ||
			!validCBLText(book.Volume, 50, false) ||
			!validCBLText(book.Year, 50, false) ||
			len(book.Databases) > 32 {
			return CBLReadingList{}, fmt.Errorf(
				"invalid CBL entry at position %d",
				position+1,
			)
		}

		references := make(
			[]CBLDatabaseReference, 0, len(book.Databases),
		)

		for _, reference := range book.Databases {
			if !validCBLText(reference.Name, 100, true) ||
				!validCBLText(reference.SeriesID, 200, false) ||
				!validCBLText(reference.IssueID, 200, false) {
				return CBLReadingList{}, fmt.Errorf(
					"invalid external ID at position %d",
					position+1,
				)
			}

			references = append(references, reference)
		}

		if strings.TrimSpace(book.Number) == "" &&
			!hasCBLExternalIdentity(references) {
			return CBLReadingList{}, fmt.Errorf(
				"unnumbered CBL entry without external identity at position %d",
				position+1,
			)
		}

		startYear, volume := parseCBLVolume(book.Volume)

		result.Entries = append(result.Entries, CBLEntry{
			Position: position + 1,
			Comic: database.ComicReference{
				Series:          strings.TrimSpace(book.Series),
				Number:          strings.TrimSpace(book.Number),
				Publisher:       strings.TrimSpace(book.Publisher),
				StartYear:       startYear,
				RunVolume:       volume,
				PublicationYear: parseCBLYear(book.Year),

				// CBL does not reliably distinguish regular
				// issues, annuals, variants and collected editions.
				NumberKind: "unknown",
			},
			Databases: references,
			RawVolume: book.Volume,
			RawYear:   book.Year,
		})
	}

	return result, nil
}

// hasCBLExternalIdentity recognizes supported external
// issue identifiers for entries without an issue number.
//
// An external identity permits preserving an unnumbered
// reference. It does not establish a local comic match.
func hasCBLExternalIdentity(
	references []CBLDatabaseReference,
) bool {
	for _, reference := range references {
		switch strings.ToLower(strings.TrimSpace(reference.Name)) {
		case "cv", "metron":
		default:
			continue
		}

		seriesID, seriesErr := strconv.ParseUint(
			strings.TrimSpace(reference.SeriesID), 10, 64,
		)

		issueID, issueErr := strconv.ParseUint(
			strings.TrimSpace(reference.IssueID), 10, 64,
		)

		if seriesErr == nil &&
			issueErr == nil &&
			seriesID > 0 &&
			issueID > 0 {
			return true
		}
	}

	return false
}
