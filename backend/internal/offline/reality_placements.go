package offline

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"hermes/internal/database"
)

// AutomaticRealitySourceID identifies automatically discovered
// reality memberships independently of curated chronology.
const AutomaticRealitySourceID = "gcd-automatic-reality-memberships-v1"

var earthDesignationPattern = regexp.MustCompile(
	`^earth-[0-9]+[a-z]?$`,
)

// realityContinuityIdentity maps explicit Marvel Earth
// designations to stable continuity identifiers.
//
// DC identities require a separate reviewed mapping because
// Earth designations can be reused across different eras.
func realityContinuityIdentity(
	reality Reality,
) (string, string, bool) {
	if reality.ID <= 0 ||
		reality.Franchise != "marvel" {
		return "", "", false
	}

	designation := strings.ToLower(
		strings.TrimSpace(reality.Designation),
	)

	designation = strings.ReplaceAll(
		designation, " ", "-",
	)

	if !earthDesignationPattern.MatchString(designation) ||
		len(designation) > 100 {
		return "", "", false
	}

	return "marvel-" + designation,
		"Earth-" + strings.TrimPrefix(
			designation, "earth-",
		), true
}

// automaticRealityItem constructs a sourced issue membership
// without claiming a fictional year or reading sequence.
func automaticRealityItem(
	identity RealityIdentityResult,
	reality Reality,
) (database.ChronologyImportItem, bool) {
	if identity.Status != "matched" ||
		identity.IssueID <= 0 ||
		!validRealityReference(identity.Reference) {
		return database.ChronologyImportItem{}, false
	}

	if _, _, valid := realityContinuityIdentity(
		reality,
	); !valid {
		return database.ChronologyImportItem{}, false
	}

	reference := identity.Reference

	return database.ChronologyImportItem{
		Key: fmt.Sprintf(
			"gcd-issue-%d",
			identity.IssueID,
		),
		Title: fmt.Sprintf(
			"%s #%s",
			reference.Series,
			reference.Number,
		),
		Comic:      reference,
		Precision:  "unknown",
		Confidence: "supported",
		DateLabel:  "Fictional date unknown",
		Reference: fmt.Sprintf(
			"https://www.comics.org/issue/%d/",
			identity.IssueID,
		),
		Notes: "Documented catalog reality association. " +
			"This does not establish the fictional date, " +
			"reading order, or setting of every story.",
	}, true
}

// AutomaticRealityPlacementResult summarizes the placement
// candidates produced by one catalog identity.
type AutomaticRealityPlacementResult struct {
	Added    int
	Existing int
	Skipped  int
}

// ensureRealityContinuity preserves existing continuity
// names and creates only supported, explicit Earth identities.
func ensureRealityContinuity(
	ctx context.Context,
	db *sql.DB,
	reality Reality,
) (string, error) {
	id, name, valid := realityContinuityIdentity(
		reality,
	)

	if !valid {
		return "", ErrInvalidRealityQuery
	}

	_, err := db.ExecContext(ctx, `
INSERT INTO universe_continuities (
    id, universe_id, name, description, calendar
)
VALUES (?, 'marvel', ?, ?, 'relative')
ON CONFLICT(id) DO NOTHING
`, id, name,
		"Documented offline catalog reality.",
	)

	if err != nil {
		return "", err
	}

	var universe string

	err = db.QueryRowContext(ctx, `
SELECT universe_id
FROM universe_continuities
WHERE id = ?
`, id).Scan(&universe)

	if err != nil {
		return "", err
	}

	if universe != "marvel" {
		return "", fmt.Errorf(
			"continuity identity conflict",
		)
	}

	return id, nil
}

// existingRealityPlacement checks whether the complete
// issue identity is already represented in this continuity.
//
// Publication year alone is never used as a run identifier.
func existingRealityPlacement(
	ctx context.Context,
	db *sql.DB,
	continuityID string,
	identity RealityIdentityResult,
) (bool, error) {
	reference := identity.Reference

	rows, err := db.QueryContext(ctx, `
SELECT
    series_name,
    issue_number,
    publisher,
    number_kind,
    series_start_year,
    publication_year
FROM chronology_placements
WHERE continuity_id = ?
  AND series_start_year = ?
  AND (
      publication_year = ?
      OR publication_year IS NULL
  )
`, continuityID,
		reference.StartYear,
		reference.PublicationYear,
	)

	if err != nil {
		return false, err
	}

	defer rows.Close()

	for rows.Next() {
		var candidate database.ComicReference

		if err := rows.Scan(
			&candidate.Series,
			&candidate.Number,
			&candidate.Publisher,
			&candidate.NumberKind,
			&candidate.StartYear,
			&candidate.PublicationYear,
		); err != nil {
			return false, err
		}

		if normalizeEditionTitle(candidate.Series) !=
			normalizeEditionTitle(reference.Series) ||
			normalizeEditionNumber(candidate.Number) !=
				normalizeEditionNumber(reference.Number) ||
			normalizePublisher(candidate.Publisher) !=
				normalizePublisher(reference.Publisher) ||
			candidate.NumberKind != reference.NumberKind {
			continue
		}

		// A placement without a publication year may
		// already describe this issue. Avoid duplicating it.
		return true, nil
	}

	return false, rows.Err()
}

// ImportAutomaticRealityPlacements imports documented
// reality associations using the existing chronology engine.
//
// This function is intended for a serialized background
// worker. Curated placements and connections are untouched.
func ImportAutomaticRealityPlacements(
	ctx context.Context,
	db *sql.DB,
	snapshot string,
	identity RealityIdentityResult,
) (AutomaticRealityPlacementResult, error) {
	var result AutomaticRealityPlacementResult

	if identity.Status != "matched" ||
		identity.IssueID <= 0 ||
		!validRealityReference(identity.Reference) ||
		strings.TrimSpace(snapshot) == "" ||
		len(snapshot) > 200 ||
		len(identity.Realities) > 200 {
		return result, ErrInvalidRealityQuery
	}

	seen := make(map[string]bool)

	for _, reality := range identity.Realities {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		item, valid := automaticRealityItem(
			identity, reality,
		)

		if !valid {
			result.Skipped++
			continue
		}

		continuityID, _, _ :=
			realityContinuityIdentity(reality)

		if seen[continuityID] {
			continue
		}

		seen[continuityID] = true

		continuityID, err := ensureRealityContinuity(
			ctx, db, reality,
		)

		if err != nil {
			return result, err
		}

		existing, err := existingRealityPlacement(
			ctx, db, continuityID, identity,
		)

		if err != nil {
			return result, err
		}

		if existing {
			result.Existing++
			continue
		}

		if err := ctx.Err(); err != nil {
			return result, err
		}

		imported, err := database.ImportChronology(
			db,
			database.ChronologyImportInput{
				ContinuityID: continuityID,
				Source: database.ChronologyImportSource{
					ID:        AutomaticRealitySourceID,
					Name:      "Offline catalog reality memberships",
					Reference: "https://www.comics.org/",
					Version:   snapshot,
					Kind:      "metadata",
				},
				Items: []database.ChronologyImportItem{
					item,
				},
			},
		)

		if err != nil {
			return result, err
		}

		result.Added += imported.Imported
	}

	return result, nil
}
