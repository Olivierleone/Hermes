package database

import (
	"context"
	"database/sql"
	"strings"
)

const maxCollectionRunCandidates = 200

func collectionRunText(value string) string {
	return strings.ToLower(
		strings.Join(strings.Fields(value), " "),
	)
}

// ResolveCollectionRunVolume recovers missing run metadata
// from consistent indexed catalog evidence.
//
// It never guesses volume numbers, changes stored references,
// publishes mappings or opens comic archives.
func ResolveCollectionRunVolume(
	ctx context.Context,
	db *sql.DB,
	ref ComicReference,
) (*int, error) {
	if ref.RunVolume != nil {
		if *ref.RunVolume < 1 {
			return nil, nil
		}

		volume := *ref.RunVolume
		return &volume, nil
	}

	if ref.StartYear == nil ||
		*ref.StartYear < 1800 ||
		*ref.StartYear > 2199 ||
		collectionRunText(ref.Series) == "" ||
		collectionRunText(ref.Number) == "" ||
		collectionRunText(ref.Publisher) == "" ||
		ref.NumberKind != "issue" {
		return nil, nil
	}

	rows, err := db.QueryContext(ctx, `
SELECT
    series_name,
    issue_number,
    number_kind,
    publisher,
    series_start_year,
    run_volume
FROM catalog_comics
WHERE match_key = ?
ORDER BY id
LIMIT 201
`, chronologyCandidateKey(ref.Series, ref.Number))

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	resolved := 0
	count := 0
	conflict := false

	for rows.Next() {
		count++

		if count > maxCollectionRunCandidates {
			return nil, nil
		}

		var series, number, kind, publisher string
		var year, volume sql.NullInt64

		if err := rows.Scan(
			&series,
			&number,
			&kind,
			&publisher,
			&year,
			&volume,
		); err != nil {
			return nil, err
		}

		if collectionRunText(series) != collectionRunText(ref.Series) ||
			collectionRunText(number) != collectionRunText(ref.Number) ||
			collectionRunText(publisher) != collectionRunText(ref.Publisher) ||
			kind != ref.NumberKind ||
			!year.Valid ||
			year.Int64 != int64(*ref.StartYear) {
			continue
		}

		if !volume.Valid {
			continue
		}

		if volume.Int64 < 1 ||
			int64(int(volume.Int64)) != volume.Int64 {
			conflict = true
			continue
		}

		candidate := int(volume.Int64)

		if resolved != 0 && resolved != candidate {
			conflict = true
		}

		resolved = candidate
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if conflict || resolved == 0 {
		return nil, nil
	}

	return &resolved, nil
}
