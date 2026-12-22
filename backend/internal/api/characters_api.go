package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"hermes/internal/characterartwork"
	"hermes/internal/characterindex"
	"hermes/internal/database"
)

type characterProfile struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Provider    string   `json:"provider"`
	ExternalID  string   `json:"externalId"`
	IssueIDs    []string `json:"issueIds"`
	HasPortrait bool     `json:"hasPortrait"`
}

func loadBookCharacterProfiles(
	ctx context.Context,
	db *sql.DB,
	bookID string,
) ([]characterProfile, error) {
	rows, err := db.QueryContext(ctx, `
        SELECT
            c.id,c.name,c.provider,c.external_id,
            a.external_issue_id,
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
        FROM character_issue_appearances a
        JOIN characters c ON c.id=a.character_id
        JOIN books b ON b.id=a.book_id
        JOIN libraries l ON l.id=b.library_id
        WHERE a.book_id=?
          AND b.available=1
          AND l.type='comics'
          AND a.source_modified=b.modified
          AND a.source_size=b.size
        ORDER BY c.name COLLATE NOCASE,
                 c.id,a.external_issue_id
    `, bookID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]characterProfile, 0)
	indexes := make(map[int64]int)

	for rows.Next() {
		var profile characterProfile
		var issueID string

		if err := rows.Scan(
			&profile.ID,
			&profile.Name,
			&profile.Provider,
			&profile.ExternalID,
			&issueID,
			&profile.HasPortrait,
		); err != nil {
			return nil, err
		}

		index, exists := indexes[profile.ID]

		if !exists {
			index = len(result)
			indexes[profile.ID] = index
			profile.IssueIDs = make([]string, 0)
			result = append(result, profile)
		}

		if issueID != "" {
			duplicate := false

			for _, existing := range result[index].IssueIDs {
				if existing == issueID {
					duplicate = true
					break
				}
			}

			if !duplicate {
				result[index].IssueIDs = append(
					result[index].IssueIDs, issueID,
				)
			}
		}
	}

	return result, rows.Err()
}

func (a *API) bookCharacters(
	w http.ResponseWriter,
	r *http.Request,
) {
	book, ok := a.findBook(
		w, r, r.PathValue("id"),
	)

	if !ok {
		return
	}

	visible, err := a.characterSourceVisible(
		r.Context(), book,
	)

	if err != nil {
		writeError(w, 503, "Character metadata unavailable")
		return
	}

	if !visible {
		writeJSON(w, 200, map[string]any{
			"characters": []characterProfile{},
			"count":      0,
			"source":     "issue_metadata",
		})
		return
	}

	profiles, err := loadBookCharacterProfiles(
		r.Context(), a.db, book.ID,
	)

	if err != nil {
		writeError(w, 503, "Character metadata unavailable")
		return
	}

	writeJSON(w, 200, map[string]any{
		"characters": profiles,
		"count":      len(profiles),
		"source":     "issue_metadata",
	})
}

// characterArtworkDirectory derives the same directory
// used by the background character indexing worker.
func characterArtworkDirectory(
	ctx context.Context,
	db *sql.DB,
) (string, error) {
	rows, err := db.QueryContext(
		ctx, "PRAGMA database_list",
	)

	if err != nil {
		return "", err
	}

	defer rows.Close()

	for rows.Next() {
		var sequence int
		var name, filename string

		if err := rows.Scan(
			&sequence, &name, &filename,
		); err != nil {
			return "", err
		}

		if name != "main" {
			continue
		}

		if filename == "" {
			return "", fmt.Errorf(
				"persistent database unavailable",
			)
		}

		return filepath.Join(
			filepath.Dir(filename),
			"character-artwork",
			filepath.Base(filename),
		), nil
	}

	if err := rows.Err(); err != nil {
		return "", err
	}

	return "", fmt.Errorf("artwork directory unavailable")
}

// readCharacterPortrait accepts only content-addressed
// JPEG files and verifies integrity before delivery.
func readCharacterPortrait(
	directory, key, digest string,
) ([]byte, error) {
	decoded, err := hex.DecodeString(digest)

	if err != nil ||
		len(decoded) != 32 ||
		key != digest+".jpg" {
		return nil, fmt.Errorf("invalid portrait identity")
	}

	path := filepath.Join(directory, key)

	info, err := os.Lstat(path)

	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() < 1 ||
		info.Size() > characterartwork.MaxImageBytes {
		return nil, fmt.Errorf("invalid portrait file")
	}

	file, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	opened, err := file.Stat()

	if err != nil ||
		!opened.Mode().IsRegular() ||
		!os.SameFile(info, opened) {
		return nil, fmt.Errorf("portrait file changed")
	}

	data, err := io.ReadAll(io.LimitReader(
		file, characterartwork.MaxImageBytes+1,
	))

	if err != nil ||
		len(data) > characterartwork.MaxImageBytes ||
		int64(len(data)) != info.Size() {
		return nil, fmt.Errorf("invalid portrait size")
	}

	hash := sha256.Sum256(data)

	if hex.EncodeToString(hash[:]) != digest ||
		http.DetectContentType(data) != "image/jpeg" {
		return nil, fmt.Errorf("portrait integrity failure")
	}

	return data, nil
}

func (a *API) characterPortrait(
	w http.ResponseWriter,
	r *http.Request,
) {
	book, ok := a.findBook(
		w, r, r.PathValue("id"),
	)

	if !ok {
		return
	}

	visible, visibilityErr := a.characterSourceVisible(
		r.Context(), book,
	)

	if visibilityErr != nil {
		writeError(w, 503, "Portrait unavailable")
		return
	}

	if !visible {
		writeError(w, 404, "Portrait not found")
		return
	}

	characterID, err := strconv.ParseInt(
		r.PathValue("characterID"), 10, 64,
	)

	if err != nil || characterID < 1 {
		writeError(w, 404, "Portrait not found")
		return
	}

	const maxPortraitCandidates = 8

	rows, err := a.db.QueryContext(r.Context(), `
        SELECT r.cache_key,r.content_sha256
        FROM character_references r
        WHERE r.character_id=?
          AND r.source='metron'
          AND r.variant_id IS NULL
          AND r.status='ready'
          AND r.verification!='rejected'
          AND r.cache_key IS NOT NULL
          AND r.content_sha256 IS NOT NULL
          AND EXISTS (
              SELECT 1
              FROM character_issue_appearances a
              JOIN books b ON b.id=a.book_id
              JOIN libraries l ON l.id=b.library_id
              WHERE a.character_id=r.character_id
                AND a.book_id=?
                AND b.available=1
                AND l.type='comics'
                AND a.source_modified=b.modified
                AND a.source_size=b.size
          )
        ORDER BY r.id
        LIMIT 8
    `, characterID, book.ID)

	if err != nil {
		writeError(w, 503, "Portrait unavailable")
		return
	}

	candidates := make(
		[]portraitCandidate, 0, maxPortraitCandidates,
	)

	for rows.Next() {
		var candidate portraitCandidate

		if err := rows.Scan(
			&candidate.key,
			&candidate.digest,
		); err != nil {
			rows.Close()
			writeError(w, 503, "Portrait unavailable")
			return
		}

		candidates = append(candidates, candidate)
	}

	queryErr := rows.Err()
	closeErr := rows.Close()

	if queryErr != nil || closeErr != nil {
		writeError(w, 503, "Portrait unavailable")
		return
	}

	if len(candidates) == 0 {
		writeError(w, 404, "Portrait not found")
		return
	}

	directory, err := characterArtworkDirectory(
		r.Context(), a.db,
	)

	if err != nil {
		writeError(w, 503, "Portrait unavailable")
		return
	}

	data := selectCharacterPortrait(
		r.Context(), directory, candidates,
	)

	if r.Context().Err() != nil {
		return
	}

	if len(data) == 0 {
		writeError(w, 404, "Portrait not found")
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")

	w.Header().Set(
		"Content-Length", strconv.Itoa(len(data)),
	)

	w.WriteHeader(http.StatusOK)

	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

// characterSourceVisible requires a completed discovery
// matching the current effective comic metadata.
func (a *API) characterSourceVisible(
	ctx context.Context,
	book database.BookRecord,
) (bool, error) {
	source, supported, err :=
		a.characterDiscoverySource(ctx, book)

	if err != nil {
		return false, err
	}

	if !supported {
		return false, nil
	}

	fingerprint, err :=
		characterindex.DiscoveryFingerprint(source)

	if err != nil {
		return false, err
	}

	return characterDiscoveryVisible(
		ctx, a.db, book.ID,
		book.Modified, book.Size,
		fingerprint,
	)
}

func characterDiscoveryVisible(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	modified, size int64,
	fingerprint string,
) (bool, error) {
	var count int

	err := db.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM character_discovery_jobs j
        JOIN books b ON b.id=j.book_id
        JOIN libraries l ON l.id=b.library_id
        WHERE j.book_id=?
          AND j.fingerprint=?
          AND j.source_modified=?
          AND j.source_size=?
          AND j.resolver_version=?
          AND j.status='completed'
          AND b.available=1
          AND l.type='comics'
          AND b.modified=j.source_modified
          AND b.size=j.source_size
    `,
		bookID, fingerprint,
		modified, size,
		characterindex.DiscoveryVersion,
	).Scan(&count)

	return count == 1, err
}
