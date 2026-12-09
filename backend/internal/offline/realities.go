package offline

import (
	"context"
	"database/sql"
	"errors"
)

// ErrRealityCatalogUnavailable indicates that the installed
// offline snapshot does not contain the reality catalog.
var ErrRealityCatalogUnavailable = errors.New(
	"offline reality catalog unavailable",
)

// ErrInvalidRealityQuery indicates an invalid catalog request.
var ErrInvalidRealityQuery = errors.New(
	"invalid reality catalog query",
)

// Reality describes a documented fictional reality.
//
// PublicationYear refers to publication history, never
// the fictional date of a story or divergence.
type Reality struct {
	ID                       int64  `json:"id"`
	Franchise                string `json:"franchise"`
	Name                     string `json:"name"`
	Designation              string `json:"designation"`
	PublicationYear          *int   `json:"publicationYear"`
	PublicationYearUncertain bool   `json:"publicationYearUncertain"`
	IssueCount               int    `json:"issueCount"`
}

// RealityIssue identifies a comic associated with a reality.
//
// Membership does not establish an exact fictional date
// or prove that the entire comic occurs in this reality.
type RealityIssue struct {
	ID              int64  `json:"id"`
	SeriesID        int64  `json:"seriesId"`
	Series          string `json:"series"`
	Number          string `json:"number"`
	StartYear       *int   `json:"startYear"`
	Publisher       string `json:"publisher"`
	PublicationDate string `json:"publicationDate"`
}

// RealityIssuePage contains a bounded page of comic identities.
type RealityIssuePage struct {
	RealityID int64          `json:"realityId"`
	Issues    []RealityIssue `json:"issues"`
	Total     int            `json:"total"`
	Limit     int            `json:"limit"`
	Offset    int            `json:"offset"`
}

// HasRealityCatalog checks snapshot compatibility without
// requiring older metadata databases to be replaced.
func (p *Provider) HasRealityCatalog(
	ctx context.Context,
) (bool, error) {
	var version string

	err := p.db.QueryRowContext(ctx, `
SELECT value
FROM metadata_info
WHERE key = 'reality_catalog_version'
`).Scan(&version)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return version == "1", nil
}

// requireRealityCatalog checks whether the installed
// snapshot supports reality catalog queries.
func (p *Provider) requireRealityCatalog(
	ctx context.Context,
) error {
	available, err := p.HasRealityCatalog(ctx)

	if err != nil {
		return err
	}

	if !available {
		return ErrRealityCatalogUnavailable
	}

	return nil
}

// ListRealities retrieves documented reality identities
// ordered by available comic coverage.
//
// No fictional connections are inferred.
func (p *Provider) ListRealities(
	ctx context.Context,
	franchise string,
	limit, offset int,
) ([]Reality, error) {
	if franchise != "marvel" && franchise != "dc" {
		return nil, ErrInvalidRealityQuery
	}

	if limit < 1 || limit > 200 || offset < 0 {
		return nil, ErrInvalidRealityQuery
	}

	if err := p.requireRealityCatalog(ctx); err != nil {
		return nil, err
	}

	result := make([]Reality, 0)

	rows, err := p.db.QueryContext(ctx, `
SELECT
    r.id,
    r.franchise,
    r.name,
    r.designation,
    r.publication_year,
    r.publication_year_uncertain,
    COUNT(i.issue_id)
FROM reality_catalog r
LEFT JOIN reality_issues i
    ON i.reality_id = r.id
WHERE r.franchise = ?
GROUP BY r.id
ORDER BY
    COUNT(i.issue_id) DESC,
    r.name COLLATE NOCASE,
    r.id
LIMIT ? OFFSET ?
`, franchise, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var item Reality

		if err := rows.Scan(
			&item.ID,
			&item.Franchise,
			&item.Name,
			&item.Designation,
			&item.PublicationYear,
			&item.PublicationYearUncertain,
			&item.IssueCount,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	return result, rows.Err()
}

// ListRealityIssues loads comic identities for one reality
// without copying the offline catalog into the library DB.
func (p *Provider) ListRealityIssues(
	ctx context.Context,
	realityID int64,
	limit, offset int,
) (RealityIssuePage, error) {
	result := RealityIssuePage{
		RealityID: realityID,
		Issues:    make([]RealityIssue, 0),
		Limit:     limit,
		Offset:    offset,
	}

	if realityID < 1 ||
		limit < 1 ||
		limit > 200 ||
		offset < 0 {
		return result, ErrInvalidRealityQuery
	}

	if err := p.requireRealityCatalog(ctx); err != nil {
		return result, err
	}

	tx, err := p.db.BeginTx(
		ctx, &sql.TxOptions{ReadOnly: true},
	)

	if err != nil {
		return result, err
	}

	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
SELECT
    (
        SELECT COUNT(*)
        FROM reality_issues
        WHERE reality_id = r.id
    )
FROM reality_catalog r
WHERE r.id = ?
`, realityID).Scan(&result.Total)

	if err != nil {
		return result, err
	}

	rows, err := tx.QueryContext(ctx, `
SELECT
    issue_id,
    series_id,
    series_name,
    issue_number,
    series_start_year,
    publisher,
    COALESCE(publication_date, '')
FROM reality_issues
WHERE reality_id = ?
ORDER BY issue_id
LIMIT ? OFFSET ?
`, realityID, limit, offset)

	if err != nil {
		return result, err
	}

	defer rows.Close()

	for rows.Next() {
		var item RealityIssue

		if err := rows.Scan(
			&item.ID,
			&item.SeriesID,
			&item.Series,
			&item.Number,
			&item.StartYear,
			&item.Publisher,
			&item.PublicationDate,
		); err != nil {
			return result, err
		}

		result.Issues = append(result.Issues, item)
	}

	if err := rows.Err(); err != nil {
		return result, err
	}

	if err := rows.Close(); err != nil {
		return result, err
	}

	return result, tx.Commit()
}
