package database

import (
	"database/sql"
	"fmt"
)

// ChronologyImportRelationship describes an explicitly
// sourced relationship using stable placement keys.
//
// Empty endpoint source and continuity fields inherit
// the current chronology pack identity.
type ChronologyImportRelationship struct {
	FromKey string `json:"fromKey"`
	ToKey   string `json:"toKey"`

	FromContinuityID string `json:"fromContinuityId,omitempty"`
	ToContinuityID   string `json:"toContinuityId,omitempty"`

	FromSourceID string `json:"fromSourceId,omitempty"`
	ToSourceID   string `json:"toSourceId,omitempty"`

	Relationship string `json:"relationship"`
	Reference    string `json:"reference"`
	Confidence   string `json:"confidence"`
	Notes        string `json:"notes,omitempty"`
}

// chronologyRelationshipIdentity resolves source-relative
// placement references without relying on local book IDs.
func chronologyRelationshipIdentity(
	input ChronologyImportInput,
	continuityID, sourceID, key string,
) string {
	if continuityID == "" {
		continuityID = input.ContinuityID
	}

	if sourceID == "" {
		sourceID = input.Source.ID
	}

	return chronologyPlacementID(
		continuityID,
		sourceID,
		key,
	)
}

// resolveChronologyImportRelationship converts portable
// source references into persistent relationship identities.
func resolveChronologyImportRelationship(
	input ChronologyImportInput,
	item ChronologyImportRelationship,
) ChronologyConnection {
	return ChronologyConnection{
		FromPlacementID: chronologyRelationshipIdentity(
			input,
			item.FromContinuityID,
			item.FromSourceID,
			item.FromKey,
		),
		ToPlacementID: chronologyRelationshipIdentity(
			input,
			item.ToContinuityID,
			item.ToSourceID,
			item.ToKey,
		),
		Relationship:    item.Relationship,
		SourceID:        input.Source.ID,
		SourceReference: item.Reference,
		Confidence:      item.Confidence,
		Notes:           item.Notes,
	}
}

// validateChronologyImportRelationships rejects malformed,
// duplicate and insufficiently attributed relationships.
func validateChronologyImportRelationships(
	input ChronologyImportInput,
) error {
	if len(input.Relationships) > 10000 {
		return ErrInvalidChronologyImport
	}

	seen := make(map[string]bool)

	for _, item := range input.Relationships {
		if !chronologyTextValid(item.FromKey, 500, true) ||
			!chronologyTextValid(item.ToKey, 500, true) ||
			!chronologyTextValid(item.FromContinuityID, 200, false) ||
			!chronologyTextValid(item.ToContinuityID, 200, false) ||
			!chronologyTextValid(item.FromSourceID, 200, false) ||
			!chronologyTextValid(item.ToSourceID, 200, false) {
			return ErrInvalidChronologyImport
		}

		connection := resolveChronologyImportRelationship(
			input, item,
		)

		if err := validateChronologyConnection(
			connection,
		); err != nil {
			return fmt.Errorf(
				"%w: invalid relationship",
				ErrInvalidChronologyImport,
			)
		}

		key := connection.FromPlacementID + "\x00" +
			connection.ToPlacementID + "\x00" +
			connection.Relationship

		if seen[key] {
			return fmt.Errorf(
				"%w: duplicate relationship",
				ErrInvalidChronologyImport,
			)
		}

		seen[key] = true
	}

	return nil
}

// importChronologyRelationships saves documented story
// relationships after their placements have been inserted.
//
// All relationships share the chronology import transaction.
// An unresolved endpoint rolls back the entire pack.
func importChronologyRelationships(
	tx *sql.Tx,
	input ChronologyImportInput,
) (int, error) {
	count := 0

	for _, item := range input.Relationships {
		connection := resolveChronologyImportRelationship(
			input, item,
		)

		if _, err := saveChronologyConnection(
			tx, connection,
		); err != nil {
			return 0, fmt.Errorf(
				"import chronology relationship: %w",
				err,
			)
		}

		count++
	}

	return count, nil
}
