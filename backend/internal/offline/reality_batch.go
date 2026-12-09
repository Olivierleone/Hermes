package offline

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"hermes/internal/database"
)

// RealityPlacementBatch groups documented issue memberships
// so local matching indexes are reused within each import.
type RealityPlacementBatch struct {
	ContinuityID string
	Reality      Reality
	Items        []database.ChronologyImportItem
}

// PrepareRealityPlacementBatches groups supported identities
// by continuity and deduplicates stable catalog issue keys.
//
// No database writes or archive reads occur during preparation.
func PrepareRealityPlacementBatches(
	identities []RealityIdentityResult,
) ([]RealityPlacementBatch, error) {
	if len(identities) > 2000 {
		return nil, fmt.Errorf("reality identity batch limit exceeded")
	}

	groups := make(map[string]*RealityPlacementBatch)
	seen := make(map[string]bool)

	total := 0

	for _, identity := range identities {
		if len(identity.Realities) > 200 {
			return nil, fmt.Errorf("issue reality limit exceeded")
		}

		for _, reality := range identity.Realities {
			item, valid := automaticRealityItem(
				identity, reality,
			)

			if !valid {
				continue
			}

			continuityID, _, _ :=
				realityContinuityIdentity(reality)

			key := continuityID + "\x00" + item.Key

			if seen[key] {
				continue
			}

			if total >= 10000 {
				return nil, fmt.Errorf("reality placement batch limit exceeded")
			}

			seen[key] = true

			group := groups[continuityID]

			if group == nil {
				group = &RealityPlacementBatch{
					ContinuityID: continuityID,
					Reality:      reality,
					Items: make(
						[]database.ChronologyImportItem, 0,
					),
				}

				groups[continuityID] = group
			}

			group.Items = append(group.Items, item)
			total++
		}
	}

	result := make(
		[]RealityPlacementBatch, 0, len(groups),
	)

	for _, group := range groups {
		sort.Slice(group.Items, func(i, j int) bool {
			return group.Items[i].Key <
				group.Items[j].Key
		})

		result = append(result, *group)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ContinuityID <
			result[j].ContinuityID
	})

	return result, nil
}

// ImportRealityPlacementBatches imports one group at a time
// using the existing chronology engine.
//
// Existing issue placements, curated dates and relationships
// are preserved. Interrupted batches may safely be retried.
func ImportRealityPlacementBatches(
	ctx context.Context,
	db *sql.DB,
	snapshot string,
	batches []RealityPlacementBatch,
) (AutomaticRealityPlacementResult, error) {
	var result AutomaticRealityPlacementResult

	if strings.TrimSpace(snapshot) == "" ||
		len(snapshot) > 200 ||
		len(batches) > 10000 {
		return result, ErrInvalidRealityQuery
	}

	total := 0

	// Validate batch structure before performing writes.
	for _, batch := range batches {
		id, _, valid := realityContinuityIdentity(
			batch.Reality,
		)

		if !valid ||
			id != batch.ContinuityID ||
			len(batch.Items) == 0 {
			return result, ErrInvalidRealityQuery
		}

		total += len(batch.Items)

		if total > 10000 {
			return result, ErrInvalidRealityQuery
		}

		for _, item := range batch.Items {
			if !validRealityReference(item.Comic) ||
				item.Precision != "unknown" ||
				item.FictionalStartYear != nil ||
				item.FictionalEndYear != nil ||
				item.RelativeOrder != nil ||
				item.EraID != "" {
				return result, ErrInvalidRealityQuery
			}
		}
	}

	for _, batch := range batches {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		items := make(
			[]database.ChronologyImportItem,
			0, len(batch.Items),
		)

		seen := make(map[string]bool)

		for _, item := range batch.Items {
			if err := ctx.Err(); err != nil {
				return result, err
			}

			if seen[item.Key] {
				continue
			}

			seen[item.Key] = true

			existing, err := existingRealityPlacement(
				ctx,
				db,
				batch.ContinuityID,
				RealityIdentityResult{
					Reference: item.Comic,
				},
			)

			if err != nil {
				return result, err
			}

			if existing {
				result.Existing++
				continue
			}

			items = append(items, item)
		}

		if len(items) == 0 {
			continue
		}

		continuityID, err := ensureRealityContinuity(
			ctx, db, batch.Reality,
		)

		if err != nil {
			return result, err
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
				Items: items,
			},
		)

		if err != nil {
			return result, err
		}

		result.Added += imported.Imported
	}

	return result, nil
}
