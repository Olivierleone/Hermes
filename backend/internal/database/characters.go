package database

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

type CharacterImport struct {
	ExternalID int
	Name       string
	ImageURL   string
}

type BookCharacter struct {
	ID              int64  `json:"id"`
	Provider        string `json:"provider"`
	ExternalID      string `json:"externalId"`
	Name            string `json:"name"`
	ExternalIssueID string `json:"externalIssueId"`
}

type CharacterImportResult struct {
	Characters int `json:"characters"`
	References int `json:"references"`
}

// SaveMetronIssueCharacters replaces the provider's character
// associations for one issue and one current archive revision.
// Generic provider artwork does not establish a universe variant.
func SaveMetronIssueCharacters(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	issueID int,
	modified, size int64,
	characters []CharacterImport,
) (CharacterImportResult, error) {
	return saveMetronIssueCharacters(
		ctx, db, bookID, issueID,
		modified, size, characters, 0,
	)
}

// SaveIndexedMetronIssueCharacters commits appearances
// and their completion record as one atomic operation.
func SaveIndexedMetronIssueCharacters(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	issueID int,
	modified, size int64,
	characters []CharacterImport,
	indexVersion int,
) (CharacterImportResult, error) {
	if indexVersion < 1 {
		return CharacterImportResult{},
			fmt.Errorf("invalid character index version")
	}

	return saveMetronIssueCharacters(
		ctx, db, bookID, issueID,
		modified, size, characters, indexVersion,
	)
}

func saveMetronIssueCharacters(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	issueID int,
	modified, size int64,
	characters []CharacterImport,
	indexVersion int,
) (CharacterImportResult, error) {
	var result CharacterImportResult

	if strings.TrimSpace(bookID) == "" ||
		issueID < 1 || size < 0 ||
		len(characters) > 500 {
		return result, fmt.Errorf("invalid character import")
	}

	seen := make(map[int]bool)

	for _, character := range characters {
		if character.ExternalID < 1 ||
			strings.TrimSpace(character.Name) == "" ||
			len(character.Name) > 1024 ||
			len(character.ImageURL) > 8192 {
			return result, fmt.Errorf("invalid character metadata")
		}

		if seen[character.ExternalID] {
			return result, fmt.Errorf("duplicate character identity")
		}

		seen[character.ExternalID] = true
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	var actualModified, actualSize int64

	err = tx.QueryRowContext(ctx, `
        SELECT modified, size
        FROM books
        WHERE id = ? AND available = 1
    `, bookID).Scan(&actualModified, &actualSize)

	if err != nil {
		return result, err
	}

	if actualModified != modified ||
		actualSize != size {
		return result, fmt.Errorf("stale archive revision")
	}

	externalIssueID := strconv.Itoa(issueID)

	// Refresh only this provider's associations for this issue.
	// Other issues in the same omnibus remain untouched.
	_, err = tx.ExecContext(ctx, `
        DELETE FROM character_issue_appearances
        WHERE book_id = ?
          AND source = 'metron'
          AND external_issue_id = ?
    `, bookID, externalIssueID)

	if err != nil {
		return result, err
	}

	for _, character := range characters {
		externalID := strconv.Itoa(character.ExternalID)
		name := strings.TrimSpace(character.Name)

		var characterID int64

		err := tx.QueryRowContext(ctx, `
            INSERT INTO characters (
                provider, external_id, name
            )
            VALUES ('metron', ?, ?)
            ON CONFLICT(provider, external_id)
            DO UPDATE SET
                name = excluded.name,
                updated_at = unixepoch()
            RETURNING id
        `, externalID, name).Scan(&characterID)

		if err != nil {
			return CharacterImportResult{}, err
		}

		_, err = tx.ExecContext(ctx, `
            INSERT INTO character_issue_appearances (
                character_id,
                book_id,
                source,
                external_issue_id,
                source_modified,
                source_size
            )
            VALUES (?, ?, 'metron', ?, ?, ?)
        `,
			characterID,
			bookID,
			externalIssueID,
			modified,
			size,
		)

		if err != nil {
			return CharacterImportResult{}, err
		}

		result.Characters++

		imageURL := strings.TrimSpace(character.ImageURL)

		if imageURL == "" {
			continue
		}

		// Store the URL only. Network access and URL
		// validation belong to the secured artwork worker.
		inserted, err := tx.ExecContext(ctx, `
            INSERT INTO character_references (
                character_id,
                source,
                source_url
            )
            VALUES (?, 'metron', ?)
            ON CONFLICT DO NOTHING
        `, characterID, imageURL)

		if err != nil {
			return CharacterImportResult{}, err
		}

		count, err := inserted.RowsAffected()
		if err != nil {
			return CharacterImportResult{}, err
		}

		result.References += int(count)
	}

	if indexVersion > 0 {
		_, err := tx.ExecContext(ctx, `
        INSERT INTO character_index_completed (
            book_id,issue_id,
            source_modified,source_size,
            index_version
        )
        VALUES (?,?,?,?,?)
        ON CONFLICT(book_id,issue_id)
        DO UPDATE SET
            source_modified=excluded.source_modified,
            source_size=excluded.source_size,
            index_version=excluded.index_version,
            completed_at=unixepoch()
    `,
			bookID, issueID, modified, size, indexVersion,
		)

		if err != nil {
			return CharacterImportResult{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return CharacterImportResult{}, err
	}

	return result, nil
}

// ListBookCharacters returns current metadata-backed associations.
// Stale archive revisions and unavailable books are excluded.
// AI proposals are deliberately not included.
func ListBookCharacters(
	ctx context.Context,
	db *sql.DB,
	bookID string,
) ([]BookCharacter, error) {
	rows, err := db.QueryContext(ctx, `
        SELECT
            c.id,
            c.provider,
            c.external_id,
            c.name,
            a.external_issue_id
        FROM character_issue_appearances a
        JOIN characters c ON c.id = a.character_id
        JOIN books b ON b.id = a.book_id
        WHERE a.book_id = ?
          AND b.available = 1
          AND a.source_modified = b.modified
          AND a.source_size = b.size
        ORDER BY
            c.name COLLATE NOCASE,
            c.id,
            a.external_issue_id
    `, bookID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]BookCharacter, 0)

	for rows.Next() {
		var character BookCharacter

		if err := rows.Scan(
			&character.ID,
			&character.Provider,
			&character.ExternalID,
			&character.Name,
			&character.ExternalIssueID,
		); err != nil {
			return nil, err
		}

		result = append(result, character)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
