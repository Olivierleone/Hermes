package offline

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"
)

// RealitySearchPage contains a bounded global discovery page.
type RealitySearchPage struct {
	Realities []Reality `json:"realities"`
	Total     int       `json:"total"`
	Limit     int       `json:"limit"`
	Offset    int       `json:"offset"`
}

// SearchRealities searches documented identities and explicitly
// supplied alternate-name matches within one franchise.
func (p *Provider) SearchRealities(
	ctx context.Context,
	franchise string,
	search string,
	aliases []string,
	limit, offset int,
) (RealitySearchPage, error) {
	result := RealitySearchPage{
		Realities: make([]Reality, 0),
		Limit:     limit,
		Offset:    offset,
	}

	search = strings.TrimSpace(search)

	if (franchise != "marvel" && franchise != "dc") ||
		limit < 1 || limit > 200 || offset < 0 ||
		!utf8.ValidString(search) ||
		utf8.RuneCountInString(search) > 200 ||
		len(aliases) > 500 {
		return result, ErrInvalidRealityQuery
	}

	if err := p.requireRealityCatalog(ctx); err != nil {
		return result, err
	}

	filter := " WHERE r.franchise = ?"
	args := []any{franchise}

	if search != "" {
		filter += ` AND (
            instr(lower(r.name), lower(?)) > 0
            OR instr(lower(r.designation), lower(?)) > 0`
		args = append(args, search, search)

		if len(aliases) > 0 {
			placeholders := make([]string, 0, len(aliases))

			for _, alias := range aliases {
				placeholders = append(placeholders, "lower(?)")
				args = append(args, strings.TrimSpace(alias))
			}

			filter += ` OR lower(trim(r.designation)) IN (` +
				strings.Join(placeholders, ",") + `)`
		}

		filter += ")"
	}

	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{
		ReadOnly: true,
	})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM reality_catalog r"+filter,
		args...,
	).Scan(&result.Total)

	if err != nil {
		return result, err
	}

	if offset >= result.Total {
		return result, tx.Commit()
	}

	query := `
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
` + filter + `
GROUP BY r.id
ORDER BY
    COUNT(i.issue_id) DESC,
    r.name COLLATE NOCASE,
    r.id
LIMIT ? OFFSET ?
`

	pageArgs := append(args, limit, offset)

	rows, err := tx.QueryContext(ctx, query, pageArgs...)
	if err != nil {
		return result, err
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
			return result, err
		}

		result.Realities = append(result.Realities, item)
	}

	if err := rows.Err(); err != nil {
		return result, err
	}

	if err := rows.Close(); err != nil {
		return result, err
	}

	return result, tx.Commit()
}
