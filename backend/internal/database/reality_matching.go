package database

import (
	"context"
	"database/sql"
)

// RealityOwnership describes a conservative local match
// for a documented catalog comic.
type RealityOwnership struct {
	Status           string `json:"status"`
	BookID           string `json:"bookId"`
	Evidence         string `json:"evidence"`
	CoverModified    int64  `json:"coverModified,string"`
	CoverSize        int64  `json:"coverSize"`
	CollectedEdition bool   `json:"collectedEdition"`
	Completed        bool   `json:"completed"`
	CurrentPage      int    `json:"currentPage"`
}

// MatchRealityReferences resolves a bounded page of
// catalog comics against a consistent library snapshot.
//
// Standalone issues take priority over collected editions.
// Individual issue progress is not inferred from omnibus progress.
func MatchRealityReferencesForUser(userID string,
	ctx context.Context,
	db *sql.DB,
	references []ComicReference,
) ([]RealityOwnership, error) {
	result := make(
		[]RealityOwnership, len(references),
	)

	if len(references) == 0 {
		return result, nil
	}

	if len(references) > 200 {
		return nil, ErrInvalidChronologyImport
	}

	tx, err := db.BeginTx(
		ctx, &sql.TxOptions{ReadOnly: true},
	)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	candidates, err := loadComicMatchCandidates(tx)

	if err != nil {
		return nil, err
	}

	standalone := indexChronologyCandidates(candidates)

	collected, err := loadCollectedMatchIndex(tx)

	if err != nil {
		return nil, err
	}

	type bookState struct {
		modified    int64
		size        int64
		completed   bool
		currentPage int
	}

	cache := make(map[string]bookState)

	for position, reference := range references {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		key := chronologyCandidateKey(
			reference.Series,
			reference.Number,
		)

		match, evidence := matchWithCollectedEditions(
			reference,
			standalone[key],
			collected[key],
			true,
		)

		item := RealityOwnership{
			Status:   match.Status,
			Evidence: evidence,
		}

		if match.Status != "matched" ||
			match.BookID == "" {
			result[position] = item
			continue
		}

		state, exists := cache[match.BookID]

		if !exists {
			err := tx.QueryRowContext(ctx, `
SELECT
    b.modified,
    b.size,
    COALESCE(rp.completed, 0),
    COALESCE(rp.current_page, 0)
FROM books b
LEFT JOIN `+progressSource(userID)+` rp
    ON rp.book_id = b.id
WHERE b.id = ?
  AND b.available = 1
`, match.BookID).Scan(
				&state.modified,
				&state.size,
				&state.completed,
				&state.currentPage,
			)

			if err == sql.ErrNoRows {
				result[position] = RealityOwnership{
					Status: "missing",
				}
				continue
			}

			if err != nil {
				return nil, err
			}

			cache[match.BookID] = state
		}

		item.BookID = match.BookID
		item.CoverModified = state.modified
		item.CoverSize = state.size
		item.CollectedEdition =
			evidence == "collected_edition"

		if !item.CollectedEdition {
			item.Completed = state.completed
			item.CurrentPage = state.currentPage
		}

		result[position] = item
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}
