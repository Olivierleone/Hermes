package api

import (
	"context"
	"database/sql"
	"strconv"

	"hermes/internal/characterindex"
)

// loadRealityIssueCharacters retrieves only characters
// associated with a verified, individually indexed issue.
//
// The caller must authorize the book and calculate its
// current discovery fingerprint before calling this helper.
func loadRealityIssueCharacters(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	fingerprint string,
	gcdID int64,
) ([]directoryCharacter, bool, error) {
	result := make([]directoryCharacter, 0)

	if gcdID < 1 || bookID == "" || fingerprint == "" {
		return result, false, nil
	}

	tx, err := db.BeginTx(ctx, &sql.TxOptions{
		ReadOnly: true,
	})
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	var metronID int
	var modified, size int64

	err = tx.QueryRowContext(ctx, `
        SELECT
            i.metron_id,
            j.source_modified,
            j.source_size
        FROM character_discovery_identities i
        JOIN character_discovery_jobs j
          ON j.book_id=i.book_id
         AND j.fingerprint=i.fingerprint
        JOIN books b ON b.id=j.book_id
        JOIN libraries l ON l.id=b.library_id
        JOIN character_index_completed done
          ON done.book_id=j.book_id
         AND done.issue_id=i.metron_id
         AND done.source_modified=j.source_modified
         AND done.source_size=j.source_size
        WHERE i.book_id=?
          AND i.gcd_id=?
          AND i.fingerprint=?
          AND j.resolver_version=?
          AND done.index_version=?
          AND j.status IN ('resolved','completed','failed')
          AND b.available=1
          AND l.type='comics'
          AND lower(b.format) IN ('cbz','cbr')
          AND b.modified=j.source_modified
          AND b.size=j.source_size
    `,
		bookID,
		strconv.FormatInt(gcdID, 10),
		fingerprint,
		characterindex.DiscoveryVersion,
		characterindex.IndexVersion,
	).Scan(&metronID, &modified, &size)

	if err == sql.ErrNoRows {
		return result, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	rows, err := tx.QueryContext(ctx, `
        SELECT DISTINCT
            c.id,
            c.name,
            c.provider,
            c.external_id,
            EXISTS (
                SELECT 1
                FROM character_references ref
                WHERE ref.character_id=c.id
                  AND ref.status='ready'
                  AND ref.verification!='rejected'
                  AND ref.source='metron'
                  AND ref.variant_id IS NULL
                  AND ref.content_sha256 IS NOT NULL
                  AND ref.cache_key IS NOT NULL
                  AND ref.cache_key!=''
            )
        FROM character_issue_appearances appearance
        JOIN characters c ON c.id=appearance.character_id
        WHERE appearance.book_id=?
          AND appearance.source='metron'
          AND appearance.external_issue_id=?
          AND appearance.source_modified=?
          AND appearance.source_size=?
          AND c.provider='metron'
        ORDER BY c.name COLLATE NOCASE,c.id
    `,
		bookID,
		strconv.Itoa(metronID),
		modified,
		size,
	)

	if err != nil {
		return nil, false, err
	}

	defer rows.Close()

	for rows.Next() {
		var character directoryCharacter

		if err := rows.Scan(
			&character.ID,
			&character.Name,
			&character.Provider,
			&character.ExternalID,
			&character.HasPortrait,
		); err != nil {
			return nil, false, err
		}

		character.PortraitBookID = bookID
		result = append(result, character)
	}

	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	if err := rows.Close(); err != nil {
		return nil, false, err
	}

	if err := tx.Commit(); err != nil {
		return nil, false, err
	}

	// An explicitly indexed empty issue is valid.
	return result, true, nil
}
