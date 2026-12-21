package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"hermes/internal/characterindex"
	"hermes/internal/database"
)

const characterDirectoryPageSize = 48

type directoryCharacter struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Provider       string `json:"provider"`
	ExternalID     string `json:"externalId"`
	PortraitBookID string `json:"portraitBookId"`
	HasPortrait    bool   `json:"hasPortrait"`
}

type characterBook struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Modified int64  `json:"modified,string"`
	Size     int64  `json:"size"`
}

type characterBookCandidate struct {
	ID          string
	Fingerprint string
}

// Limit each query and close its result set before
// invoking other database helpers.
func (a *API) characterBookCandidates(
	ctx context.Context,
	characterID int64,
	after string,
) ([]characterBookCandidate, error) {
	rows, err := a.db.QueryContext(ctx, `
        SELECT DISTINCT b.id,j.fingerprint
        FROM character_issue_appearances ap
        JOIN books b ON b.id=ap.book_id
        JOIN libraries l ON l.id=b.library_id
        JOIN character_discovery_jobs j
            ON j.book_id=b.id
        WHERE ap.character_id=?
          AND b.id>?
          AND b.available=1
          AND l.type='comics'
          AND ap.source='metron'
          AND ap.source_modified=b.modified
          AND ap.source_size=b.size
          AND j.source_modified=b.modified
          AND j.source_size=b.size
          AND j.resolver_version=?
          AND j.status='completed'
        ORDER BY b.id
        LIMIT 64
    `,
		characterID, after,
		characterindex.DiscoveryVersion,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]characterBookCandidate, 0)

	for rows.Next() {
		var candidate characterBookCandidate

		if err := rows.Scan(
			&candidate.ID,
			&candidate.Fingerprint,
		); err != nil {
			return nil, err
		}

		result = append(result, candidate)
	}

	return result, rows.Err()
}

func (a *API) authorizedCharacterBook(
	ctx context.Context,
	accountID string,
	candidate characterBookCandidate,
) (characterBook, bool, error) {
	book, err := database.GetBookForUser(
		accountID, a.db, candidate.ID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return characterBook{}, false, nil
	}

	if err != nil {
		return characterBook{}, false, err
	}

	source, supported, err :=
		a.characterDiscoverySource(ctx, book)

	if err != nil {
		return characterBook{}, false, err
	}

	if !supported {
		return characterBook{}, false, nil
	}

	fingerprint, err :=
		characterindex.DiscoveryFingerprint(source)

	if err != nil {
		return characterBook{}, false, err
	}

	if fingerprint != candidate.Fingerprint {
		return characterBook{}, false, nil
	}

	return characterBook{
		ID:       book.ID,
		Title:    book.Title,
		Modified: book.Modified,
		Size:     book.Size,
	}, true, nil
}

func (a *API) findCharacterBooks(
	ctx context.Context,
	accountID string,
	characterID int64,
	after string,
	limit int,
) ([]characterBook, error) {
	result := make([]characterBook, 0)

	for len(result) < limit {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		candidates, err :=
			a.characterBookCandidates(
				ctx, characterID, after,
			)

		if err != nil {
			return nil, err
		}

		for _, candidate := range candidates {
			after = candidate.ID

			book, allowed, err :=
				a.authorizedCharacterBook(
					ctx, accountID, candidate,
				)

			if err != nil {
				return nil, err
			}

			if allowed {
				result = append(result, book)

				if len(result) >= limit {
					return result, nil
				}
			}
		}

		if len(candidates) < 64 {
			break
		}
	}

	return result, nil
}

func escapeCharacterSearch(value string) string {
	return strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	).Replace(value)
}

func loadDirectoryCandidates(
	ctx context.Context,
	db *sql.DB,
	query string,
	after int64,
) ([]directoryCharacter, error) {
	rows, err := db.QueryContext(ctx, `
        SELECT
            c.id,c.name,c.provider,c.external_id,
            EXISTS (
                SELECT 1
                FROM character_references r
                WHERE r.character_id=c.id
                  AND r.source='metron'
                  AND r.variant_id IS NULL
                  AND r.status='ready'
                  AND r.verification!='rejected'
                  AND r.cache_key IS NOT NULL
                  AND r.content_sha256 IS NOT NULL
            )
        FROM characters c
        WHERE c.id>?
          AND c.provider='metron'
          AND c.name LIKE ? ESCAPE '\'
          AND EXISTS (
              SELECT 1
              FROM character_issue_appearances ap
              WHERE ap.character_id=c.id
                AND ap.source='metron'
          )
        ORDER BY c.id
        LIMIT 64
    `, after, "%"+escapeCharacterSearch(query)+"%")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]directoryCharacter, 0)

	for rows.Next() {
		var item directoryCharacter

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Provider,
			&item.ExternalID,
			&item.HasPortrait,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	return result, rows.Err()
}

func (a *API) characterDirectory(
	w http.ResponseWriter,
	r *http.Request,
) {
	query := strings.TrimSpace(
		r.URL.Query().Get("q"),
	)

	if len(query) > 200 {
		writeError(w, 400, "Search query too long")
		return
	}

	after := int64(0)

	if raw := r.URL.Query().Get("after"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)

		if err != nil || value < 0 {
			writeError(w, 400, "Invalid character cursor")
			return
		}

		after = value
	}

	ctx := r.Context()

	result := make([]directoryCharacter, 0)

	for len(result) <= characterDirectoryPageSize {
		if ctx.Err() != nil {
			return
		}

		candidates, err := loadDirectoryCandidates(
			ctx, a.db, query, after,
		)

		if err != nil {
			writeError(w, 503, "Character directory unavailable")
			return
		}

		for _, candidate := range candidates {
			after = candidate.ID

			books, err := a.findCharacterBooks(
				ctx, userID(r), candidate.ID, "", 1,
			)

			if err != nil {
				writeError(w, 503, "Character directory unavailable")
				return
			}

			if len(books) == 0 {
				continue
			}

			candidate.PortraitBookID = books[0].ID

			result = append(result, candidate)

			if len(result) > characterDirectoryPageSize {
				break
			}
		}

		if len(candidates) < 64 {
			break
		}
	}

	hasMore := len(result) > characterDirectoryPageSize

	next := int64(0)

	if hasMore {
		result = result[:characterDirectoryPageSize]
		next = result[len(result)-1].ID
	}

	writeJSON(w, 200, map[string]any{
		"characters": result,
		"hasMore":    hasMore,
		"nextCursor": next,
		"source":     "issue_metadata",
	})
}

func (a *API) characterBooks(
	w http.ResponseWriter,
	r *http.Request,
) {
	characterID, err := strconv.ParseInt(
		r.PathValue("characterID"), 10, 64,
	)

	if err != nil || characterID < 1 {
		writeError(w, 404, "Character not found")
		return
	}

	after := r.URL.Query().Get("after")

	if len(after) > 256 {
		writeError(w, 400, "Invalid book cursor")
		return
	}

	ctx := r.Context()

	books, err := a.findCharacterBooks(
		ctx, userID(r), characterID, after,
		characterDirectoryPageSize+1,
	)

	if err != nil {
		writeError(w, 503, "Character appearances unavailable")
		return
	}

	if len(books) == 0 && after == "" {
		writeError(w, 404, "Character not found")
		return
	}

	hasMore := len(books) > characterDirectoryPageSize
	next := ""

	if hasMore {
		books = books[:characterDirectoryPageSize]
		next = books[len(books)-1].ID
	}

	writeJSON(w, 200, map[string]any{
		"characterId": characterID,
		"books":       books,
		"hasMore":     hasMore,
		"nextCursor":  next,
		"source":      "issue_metadata",
	})
}
