package offline

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SynopsisProvider exposes an independent read-only
// snapshot of original comic issue descriptions.
type SynopsisProvider struct {
	db *sql.DB
}

// SynopsisStory contains one documented story within an issue.
type SynopsisStory struct {
	Number   int    `json:"number"`
	Title    string `json:"title"`
	Synopsis string `json:"synopsis"`
}

// IssueSynopsis describes an original issue independently
// of its local archive or collected edition.
type IssueSynopsis struct {
	PageID          int64           `json:"pageId"`
	RevisionID      int64           `json:"revisionId"`
	ArticleTitle    string          `json:"articleTitle"`
	Series          string          `json:"series"`
	IssueNumber     string          `json:"issueNumber"`
	PublicationYear int             `json:"publicationYear"`
	ReleaseDate     string          `json:"releaseDate"`
	SourceURL       string          `json:"sourceUrl"`
	Source          string          `json:"source"`
	Stories         []SynopsisStory `json:"stories"`
}

// SynopsisResult distinguishes missing, ambiguous and
// successfully resolved descriptions.
type SynopsisResult struct {
	Status string         `json:"status"`
	Issue  *IssueSynopsis `json:"issue,omitempty"`
}

// OpenSynopsis validates and opens an existing synopsis index.
// It never creates a missing database or modifies its contents.
func OpenSynopsis(path string) (*SynopsisProvider, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absolute)
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("synopsis index must be a regular file")
	}

	normalized := filepath.ToSlash(absolute)

	if !strings.HasPrefix(normalized, "/") {
		normalized = "/" + normalized
	}

	uri := url.URL{
		Scheme:   "file",
		Path:     normalized,
		RawQuery: "mode=ro&_pragma=query_only(1)",
	}

	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)

	var version, source string

	err = db.QueryRow(`
SELECT
    COALESCE(MAX(CASE
        WHEN key = 'schema_version' THEN value END), ''),
    COALESCE(MAX(CASE
        WHEN key = 'source' THEN value END), '')
FROM source_info
`).Scan(&version, &source)

	if err != nil {
		db.Close()
		return nil, fmt.Errorf("synopsis validation: %w", err)
	}

	if version != "1" || source != "Marvel Database" {
		db.Close()
		return nil, fmt.Errorf("unsupported synopsis snapshot")
	}

	for _, query := range []string{
		`SELECT page_id, revision_id, article_title,
            series, series_key, issue_number, number_key,
            publication_year, release_date, source_url
         FROM issue_synopses LIMIT 0`,
		`SELECT page_id, story_number, story_title, synopsis
         FROM story_sections LIMIT 0`,
	} {
		rows, err := db.Query(query)

		if err != nil {
			db.Close()
			return nil, fmt.Errorf("synopsis schema: %w", err)
		}

		rows.Close()
	}

	return &SynopsisProvider{db: db}, nil
}

// Close releases the independent synopsis database.
func (p *SynopsisProvider) Close() error {
	return p.db.Close()
}

// synopsisSeriesKey mirrors the offline index's conservative
// series normalization for ordinary Latin comic titles.
func synopsisSeriesKey(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "\u2019", "'")
	value = strings.TrimPrefix(value, "the ")

	return strings.Join(strings.Fields(value), " ")
}

// synopsisNumberKey normalizes numeric issue numbers while
// preserving meaningful suffixes.
func synopsisNumberKey(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimSpace(strings.TrimLeft(value, "#"))

	numeric := value != ""

	for _, char := range value {
		if char < '0' || char > '9' {
			numeric = false
			break
		}
	}

	if numeric {
		if number, err := strconv.ParseUint(value, 10, 64); err == nil {
			return strconv.FormatUint(number, 10)
		}
	}

	return strings.ToLower(value)
}

// LookupIssue retrieves a uniquely matching synopsis candidate.
// It requires an explicit Marvel publisher and publication year.
//
// A unique synopsis candidate is not proof of complete catalog
// identity. Catalog identity verification belongs to the caller.
func (p *SynopsisProvider) LookupIssue(
	ctx context.Context,
	publisher, series, number string,
	publicationYear int,
) (SynopsisResult, error) {
	publisher = strings.ToLower(strings.TrimSpace(publisher))

	switch publisher {
	case "marvel", "marvel comics", "marvel entertainment":
	default:
		return SynopsisResult{Status: "unsupported"}, nil
	}

	seriesKey := synopsisSeriesKey(series)
	numberKey := synopsisNumberKey(number)

	if seriesKey == "" || numberKey == "" ||
		publicationYear < 1 || publicationYear > 9999 {
		return SynopsisResult{Status: "insufficient_identity"}, nil
	}

	rows, err := p.db.QueryContext(ctx, `
SELECT
    page_id,
    revision_id,
    article_title,
    series,
    issue_number,
    publication_year,
    release_date,
    source_url
FROM issue_synopses
WHERE series_key = ?
    AND number_key = ?
    AND publication_year = ?
ORDER BY page_id
LIMIT 2
`, seriesKey, numberKey, publicationYear)

	if err != nil {
		return SynopsisResult{}, err
	}

	candidates := make([]IssueSynopsis, 0, 2)

	for rows.Next() {
		var issue IssueSynopsis

		if err := rows.Scan(
			&issue.PageID,
			&issue.RevisionID,
			&issue.ArticleTitle,
			&issue.Series,
			&issue.IssueNumber,
			&issue.PublicationYear,
			&issue.ReleaseDate,
			&issue.SourceURL,
		); err != nil {
			rows.Close()
			return SynopsisResult{}, err
		}

		candidates = append(candidates, issue)
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return SynopsisResult{}, err
	}

	if len(candidates) == 0 {
		return SynopsisResult{Status: "missing"}, nil
	}

	if len(candidates) != 1 {
		return SynopsisResult{Status: "ambiguous"}, nil
	}

	issue := candidates[0]
	issue.Source = "Marvel Database"
	issue.Stories = make([]SynopsisStory, 0)

	stories, err := p.db.QueryContext(ctx, `
SELECT story_number, story_title, synopsis
FROM story_sections
WHERE page_id = ?
ORDER BY story_number
LIMIT 32
`, issue.PageID)

	if err != nil {
		return SynopsisResult{}, err
	}

	defer stories.Close()

	for stories.Next() {
		var story SynopsisStory

		if err := stories.Scan(
			&story.Number,
			&story.Title,
			&story.Synopsis,
		); err != nil {
			return SynopsisResult{}, err
		}

		if strings.TrimSpace(story.Synopsis) != "" {
			issue.Stories = append(issue.Stories, story)
		}
	}

	if err := stories.Err(); err != nil {
		return SynopsisResult{}, err
	}

	if len(issue.Stories) == 0 {
		return SynopsisResult{Status: "missing"}, nil
	}

	return SynopsisResult{
		Status: "candidate",
		Issue:  &issue,
	}, nil
}
