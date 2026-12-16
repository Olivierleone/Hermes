package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"hermes/internal/characterindex"
	"hermes/internal/database"
	"hermes/internal/offline"
)

// realityCharacters returns character identities from
// documented, locally matched standalone issues.
//
// A comic's reality membership is not proof of a
// character's native universe or specific incarnation.
func (a *API) realityCharacters(
	w http.ResponseWriter,
	r *http.Request,
) {
	if a.offlineProvider == nil {
		realityFailure(
			w, offline.ErrRealityCatalogUnavailable,
		)
		return
	}

	id, err := strconv.ParseInt(
		r.PathValue("id"), 10, 64,
	)

	if err != nil || id < 1 {
		realityFailure(
			w, offline.ErrInvalidRealityQuery,
		)
		return
	}

	_, offset, err := realityPagination(r)

	if err != nil {
		realityFailure(w, err)
		return
	}

	ctx := r.Context()

	const issuePageSize = 48

	page, err := a.offlineProvider.ListRealityIssues(
		ctx, id, issuePageSize, offset,
	)

	if err != nil {
		realityFailure(w, err)
		return
	}

	references := make(
		[]database.ComicReference, len(page.Issues),
	)

	for index, issue := range page.Issues {
		references[index] = database.ComicReference{
			Series:     issue.Series,
			Number:     issue.Number,
			NumberKind: "unknown",
			Publisher:  issue.Publisher,
			StartYear:  issue.StartYear,
			PublicationYear: realityPublicationYear(
				issue.PublicationDate,
			),
		}
	}

	ownership, err :=
		database.MatchRealityReferencesForUser(
			userID(r), ctx, a.db, references,
		)

	if err != nil {
		realityFailure(w, err)
		return
	}

	result := make([]directoryCharacter, 0)
	seen := make(map[int64]bool)
	seenBooks := make(map[string]bool)

	matchedIssues := 0
	indexedIssues := 0

	for _, owner := range ownership {
		if ctx.Err() != nil {
			return
		}

		// Never promote an entire omnibus's character
		// list into the selected reality.
		if owner.BookID == "" ||
			owner.CollectedEdition ||
			owner.Status != "matched" ||
			seenBooks[owner.BookID] {
			continue
		}

		seenBooks[owner.BookID] = true
		matchedIssues++

		book, err := database.GetBookForUser(
			userID(r), a.db, owner.BookID,
		)

		if errors.Is(err, sql.ErrNoRows) {
			continue
		}

		if err != nil {
			realityFailure(w, err)
			return
		}

		source, supported, err :=
			a.characterDiscoverySource(ctx, book)

		if err != nil {
			realityFailure(w, err)
			return
		}

		if !supported ||
			len(source.References) != 1 {
			continue
		}

		fingerprint, err :=
			characterindex.DiscoveryFingerprint(source)

		if err != nil {
			realityFailure(w, err)
			return
		}

		var completed int

		err = a.db.QueryRowContext(ctx, `
            SELECT COUNT(*)
            FROM character_discovery_jobs
            WHERE book_id=?
              AND fingerprint=?
              AND source_modified=?
              AND source_size=?
              AND resolver_version=?
              AND status='completed'
        `,
			book.ID,
			fingerprint,
			book.Modified,
			book.Size,
			characterindex.DiscoveryVersion,
		).Scan(&completed)

		if err != nil {
			realityFailure(w, err)
			return
		}

		if completed != 1 {
			continue
		}

		indexedIssues++

		profiles, err :=
			loadBookCharacterProfiles(
				ctx, a.db, book.ID,
			)

		if err != nil {
			realityFailure(w, err)
			return
		}

		for _, profile := range profiles {
			if profile.Provider != "metron" ||
				seen[profile.ID] {
				continue
			}

			seen[profile.ID] = true

			result = append(
				result, directoryCharacter{
					ID:             profile.ID,
					Name:           profile.Name,
					Provider:       profile.Provider,
					ExternalID:     profile.ExternalID,
					PortraitBookID: book.ID,
					HasPortrait:    profile.HasPortrait,
				},
			)
		}
	}

	next := offset + len(page.Issues)

	hasMore := len(page.Issues) > 0 &&
		next < page.Total

	writeJSON(w, 200, map[string]any{
		"realityId":     id,
		"characters":    result,
		"matchedIssues": matchedIssues,
		"indexedIssues": indexedIssues,
		"scannedIssues": len(page.Issues),
		"totalIssues":   page.Total,
		"nextOffset":    next,
		"hasMore":       hasMore,
		"source":        "documented_issue_membership",
	})
}
