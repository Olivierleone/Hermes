package database

import (
	"database/sql"
	"sort"
	"strings"
)

// SeriesIdentityCandidate describes catalog evidence for
// a possible local series run. It is not a confirmation.
type SeriesIdentityCandidate struct {
	SeriesID      string  `json:"seriesId"`
	SeriesName    string  `json:"seriesName"`
	StartYear     int     `json:"startYear"`
	Publisher     string  `json:"publisher"`
	OwnedIssues   int     `json:"ownedIssues"`
	MatchedIssues int     `json:"matchedIssues"`
	Coverage      float64 `json:"coverage"`
}

// DiscoverSeriesIdentityCandidates ranks known catalog runs
// using distinct regular issues from the current local series.
//
// Discovery never modifies metadata, ownership or archives.
func DiscoverSeriesIdentityCandidates(
	db *sql.DB,
	seriesID string,
) ([]SeriesIdentityCandidate, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
SELECT
    COALESCE(o.series, m.series),
    COALESCE(o.number, m.number),
    COALESCE(o.number_kind, c.number_kind)
`+currentSeriesMembership+`
AND s.id = ?
`, seriesID)

	if err != nil {
		return nil, err
	}

	owned := make(map[string]bool)
	seriesName := ""

	for rows.Next() {
		var name, number, kind string

		if err := rows.Scan(&name, &number, &kind); err != nil {
			rows.Close()
			return nil, err
		}

		if kind != "issue" {
			continue
		}

		name = normalizeComicMatchText(name)
		number = normalizeComicMatchNumber(number)

		if name == "" || number == "" {
			continue
		}

		if seriesName != "" && seriesName != name {
			rows.Close()
			return []SeriesIdentityCandidate{}, nil
		}

		seriesName = name
		owned[number] = true
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	result := make([]SeriesIdentityCandidate, 0)

	if len(owned) < 2 {
		return result, nil
	}

	statement, err := tx.Prepare(`
SELECT series_start_year, publisher, number_kind
FROM catalog_comics
WHERE match_key = ?
  AND series_start_year IS NOT NULL
  AND number_kind IN ('issue', 'unknown', '')
`)
	if err != nil {
		return nil, err
	}
	defer statement.Close()

	type runEvidence struct {
		issues     map[string]bool
		publishers map[string]string
	}

	runs := make(map[int]*runEvidence)

	for number := range owned {
		matches, err := statement.Query(
			chronologyCandidateKey(seriesName, number),
		)
		if err != nil {
			return nil, err
		}

		for matches.Next() {
			var year int
			var publisher, kind string

			if err := matches.Scan(
				&year, &publisher, &kind,
			); err != nil {
				matches.Close()
				return nil, err
			}

			run := runs[year]

			if run == nil {
				run = &runEvidence{
					issues:     make(map[string]bool),
					publishers: make(map[string]string),
				}

				runs[year] = run
			}

			run.issues[number] = true

			publisher = strings.TrimSpace(publisher)

			if publisher != "" {
				run.publishers[normalizeComicMatchText(publisher)] = publisher
			}
		}

		if err := matches.Err(); err != nil {
			matches.Close()
			return nil, err
		}

		if err := matches.Close(); err != nil {
			return nil, err
		}
	}

	for year, run := range runs {
		if len(run.issues) < 2 {
			continue
		}

		publisher := ""

		// Conflicting publisher evidence is left unresolved.
		if len(run.publishers) == 1 {
			for _, value := range run.publishers {
				publisher = value
			}
		}

		result = append(result, SeriesIdentityCandidate{
			SeriesID:      seriesID,
			SeriesName:    seriesName,
			StartYear:     year,
			Publisher:     publisher,
			OwnedIssues:   len(owned),
			MatchedIssues: len(run.issues),
			Coverage: float64(len(run.issues)) /
				float64(len(owned)),
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].MatchedIssues != result[j].MatchedIssues {
			return result[i].MatchedIssues >
				result[j].MatchedIssues
		}

		return result[i].StartYear < result[j].StartYear
	})

	if err := statement.Close(); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}
