package database

import (
	"database/sql"
	"fmt"
	"strings"
)

// SeriesIdentityOverride stores confirmed series-run information
// independently of automatically extracted metadata.
type SeriesIdentityOverride struct {
	SeriesID  string `json:"seriesId"`
	Publisher string `json:"publisher"`
	StartYear int    `json:"startYear"`
	EndYear   *int   `json:"endYear"`
	RunVolume *int   `json:"runVolume"`
	Evidence  string `json:"evidence"`
}

// ValidateSeriesIdentityOverride rejects incomplete or
// contradictory series identification information.
func ValidateSeriesIdentityOverride(
	input SeriesIdentityOverride,
) error {
	if strings.TrimSpace(input.SeriesID) == "" {
		return fmt.Errorf("series ID is required")
	}

	if input.StartYear < 1 || input.StartYear > 9999 {
		return fmt.Errorf("invalid series start year")
	}

	if input.EndYear != nil &&
		(*input.EndYear < input.StartYear ||
			*input.EndYear > 9999) {
		return fmt.Errorf("invalid series end year")
	}

	if input.RunVolume != nil &&
		(*input.RunVolume < 1 ||
			*input.RunVolume > 999999) {
		return fmt.Errorf("invalid series run volume")
	}

	if len(input.Publisher) > 500 {
		return fmt.Errorf("publisher is too long")
	}

	if strings.TrimSpace(input.Evidence) == "" ||
		len(input.Evidence) > 4096 {
		return fmt.Errorf("valid identification evidence is required")
	}

	return nil
}

// SaveSeriesIdentityOverride records a confirmed identity
// without modifying archive metadata or reading progress.
func SaveSeriesIdentityOverride(
	db *sql.DB,
	input SeriesIdentityOverride,
) error {
	if err := ValidateSeriesIdentityOverride(input); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
INSERT INTO series_identity_overrides (
    series_id, publisher, start_year,
    end_year, run_volume, evidence
)
SELECT id, ?, ?, ?, ?, ?
FROM series
WHERE id = ?
ON CONFLICT(series_id) DO UPDATE SET
    publisher = excluded.publisher,
    start_year = excluded.start_year,
    end_year = excluded.end_year,
    run_volume = excluded.run_volume,
    evidence = excluded.evidence,
    updated_at = unixepoch()
`,
		strings.TrimSpace(input.Publisher),
		input.StartYear,
		input.EndYear,
		input.RunVolume,
		strings.TrimSpace(input.Evidence),
		input.SeriesID,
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

	if _, err := tx.Exec(`
DELETE FROM series_identity_members
WHERE series_id = ?
`, input.SeriesID); err != nil {
		return err
	}

	if _, err := tx.Exec(`
INSERT INTO series_identity_members (
    series_id, book_id,
    source_modified, source_size
)
SELECT s.id, b.id, b.modified, b.size
`+currentSeriesMembership+`
AND s.id = ?
`, input.SeriesID); err != nil {
		return err
	}

	return tx.Commit()
}

// GetSeriesIdentityOverride retrieves a confirmed identity.
// Returns sql.ErrNoRows when no confirmation exists.
func GetSeriesIdentityOverride(
	db *sql.DB,
	seriesID string,
) (SeriesIdentityOverride, error) {
	var result SeriesIdentityOverride

	err := db.QueryRow(`
SELECT series_id, publisher, start_year,
       end_year, run_volume, evidence
FROM series_identity_overrides
WHERE series_id = ?
`, seriesID).Scan(
		&result.SeriesID,
		&result.Publisher,
		&result.StartYear,
		&result.EndYear,
		&result.RunVolume,
		&result.Evidence,
	)

	return result, err
}

// ResetSeriesIdentityOverride removes a confirmed identity,
// restoring automatically extracted series information.
func ResetSeriesIdentityOverride(
	db *sql.DB,
	seriesID string,
) error {
	_, err := db.Exec(`
DELETE FROM series_identity_overrides
WHERE series_id = ?
`, seriesID)

	return err
}
