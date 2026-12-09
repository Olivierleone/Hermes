package offline

import (
	"context"
	"strconv"
	"strings"

	"hermes/internal/database"
)

// VerifySynopsisIdentity checks that an original issue reference
// resolves uniquely within the installed GCD catalog.
//
// It does not treat a collection printing or wiki volume number
// as an original comic run identifier.
func (p *Provider) VerifySynopsisIdentity(
	ctx context.Context,
	reference database.ComicReference,
) (bool, error) {
	if reference.StartYear == nil ||
		reference.PublicationYear == nil {
		return false, nil
	}

	publisher := strings.ToLower(
		strings.TrimSpace(reference.Publisher),
	)

	switch publisher {
	case "marvel", "marvel comics", "marvel entertainment":
	default:
		return false, nil
	}

	if reference.NumberKind != "issue" {
		return false, nil
	}

	series := synopsisSeriesKey(reference.Series)
	number := synopsisNumberKey(reference.Number)

	if series == "" || number == "" {
		return false, nil
	}

	rows, err := p.db.QueryContext(ctx, `
SELECT
    i.id,
    s.year_began
FROM issues i
JOIN series s ON s.id = i.series_id
JOIN publishers pub ON pub.id = s.publisher_id
WHERE (
    s.name COLLATE NOCASE = ?
    OR s.name COLLATE NOCASE = ?
)
AND lower(pub.name) IN (
    'marvel', 'marvel comics', 'marvel entertainment'
)
AND s.language_id = 25
AND s.year_began_uncertain = 0
AND i.variant_of_id IS NULL
AND i.number = ?
AND substr(i.key_date, 1, 4) = ?
ORDER BY i.id
LIMIT 2
`, series, "the "+series, number,
		strings.TrimSpace(
			synopsisYearKey(*reference.PublicationYear),
		),
	)

	if err != nil {
		return false, err
	}

	defer rows.Close()

	count := 0
	startYear := 0

	for rows.Next() {
		var issueID int64
		var year int

		if err := rows.Scan(
			&issueID, &year,
		); err != nil {
			return false, err
		}

		count++
		startYear = year
	}

	if err := rows.Err(); err != nil {
		return false, err
	}

	return count == 1 &&
		startYear == *reference.StartYear, nil
}

// synopsisYearKey formats the catalog publication year.
func synopsisYearKey(year int) string {
	return strconv.Itoa(year)
}
