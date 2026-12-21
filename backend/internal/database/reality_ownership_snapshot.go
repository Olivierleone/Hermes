package database

import (
	"context"
	"database/sql"
	"errors"
)

// realityContextQuerier propagates request cancellation through
// existing matching loaders without changing their query contract.
type realityContextQuerier struct {
	ctx context.Context
	tx  *sql.Tx
}

func (q realityContextQuerier) Query(
	query string,
	args ...any,
) (*sql.Rows, error) {
	return q.tx.QueryContext(q.ctx, query, args...)
}

// realitySnapshotBook contains current archive identity and
// account-specific reading progress.
type realitySnapshotBook struct {
	modified    int64
	size        int64
	completed   bool
	currentPage int
}

// RealityOwnershipSnapshot contains a request-local view of
// available comic identities and account reading progress.
//
// Matching does not retain a database connection or open archives.
type RealityOwnershipSnapshot struct {
	standalone map[string][]ComicMatchCandidate
	collected  collectedMatchIndex
	books      map[string]realitySnapshotBook
}

// LoadRealityOwnershipSnapshot captures local matching evidence
// and reading progress inside one consistent read transaction.
func LoadRealityOwnershipSnapshot(
	ctx context.Context,
	db *sql.DB,
	userID string,
) (*RealityOwnershipSnapshot, error) {
	if userID == "" {
		return nil, errors.New("account required")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tx, err := db.BeginTx(
		ctx, &sql.TxOptions{ReadOnly: true},
	)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	candidates, err := loadComicMatchCandidates(realityContextQuerier{ctx: ctx, tx: tx})
	if err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	collected, err := loadCollectedMatchIndex(realityContextQuerier{ctx: ctx, tx: tx})
	if err != nil {
		return nil, err
	}

	books := make(map[string]realitySnapshotBook)

	rows, err := tx.QueryContext(ctx, `
SELECT
    b.id,
    b.modified,
    b.size,
    COALESCE(rp.completed, 0),
    COALESCE(rp.current_page, 0)
FROM books b
JOIN libraries l ON l.id = b.library_id
LEFT JOIN user_reading_progress rp
    ON rp.book_id = b.id
    AND rp.user_id = ?
WHERE b.available = 1
  AND l.type = 'comics'
`, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var id string
		var state realitySnapshotBook

		if err := rows.Scan(
			&id,
			&state.modified,
			&state.size,
			&state.completed,
			&state.currentPage,
		); err != nil {
			return nil, err
		}

		books[id] = state
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Build the standalone index after releasing SQLite.
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	standalone := indexChronologyCandidates(candidates)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return &RealityOwnershipSnapshot{
		standalone: standalone,
		collected:  collected,
		books:      books,
	}, nil
}

// Match resolves one original comic against captured evidence.
// Standalone matches retain priority over collected editions.
func (s *RealityOwnershipSnapshot) Match(
	reference ComicReference,
) RealityOwnership {
	key := chronologyCandidateKey(
		reference.Series,
		reference.Number,
	)

	match, evidence := matchWithCollectedEditions(
		reference,
		s.standalone[key],
		s.collected[key],
		true,
	)

	result := RealityOwnership{
		Status:   match.Status,
		Evidence: evidence,
	}

	if match.Status != "matched" || match.BookID == "" {
		return result
	}

	state, exists := s.books[match.BookID]

	if !exists {
		return RealityOwnership{
			Status: "missing",
		}
	}

	result.BookID = match.BookID
	result.CoverModified = state.modified
	result.CoverSize = state.size
	result.CollectedEdition = evidence == "collected_edition"

	// Archive progress cannot establish individual issue progress.
	if !result.CollectedEdition {
		result.Completed = state.completed
		result.CurrentPage = state.currentPage
	}

	return result
}

// MatchBatch resolves a bounded set without additional SQL queries.
func (s *RealityOwnershipSnapshot) MatchBatch(
	ctx context.Context,
	references []ComicReference,
) ([]RealityOwnership, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(references) > 200 {
		return nil, ErrInvalidChronologyImport
	}

	result := make([]RealityOwnership, len(references))

	for index, reference := range references {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		result[index] = s.Match(reference)
	}

	return result, nil
}
