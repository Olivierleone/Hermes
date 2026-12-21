package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

func (a *API) attachCollectionOrigins(
	ctx context.Context,
	book database.BookRecord,
	refs []omnibus.IssueReference,
) error {
	if a.offlineProvider == nil {
		return nil
	}

	var source, reference string

	err := a.db.QueryRowContext(ctx, `
        SELECT source, reference
        FROM collected_editions
        WHERE book_id = ?
          AND source_modified = ?
          AND source_size = ?
    `, book.ID, book.Modified, book.Size).Scan(
		&source, &reference,
	)
	if err != nil {
		return err
	}

	prefix := "Grand Comics Database " +
		a.offlineProvider.Snapshot + " ("

	if !strings.HasPrefix(source, prefix) {
		return nil
	}

	const urlPrefix = "https://www.comics.org/issue/"

	if !strings.HasPrefix(reference, urlPrefix) {
		return fmt.Errorf("invalid collection origin reference")
	}

	raw := strings.TrimSuffix(
		strings.TrimPrefix(reference, urlPrefix), "/",
	)

	editionID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || editionID < 1 {
		return fmt.Errorf("invalid collection origin ID")
	}

	origins, err := a.offlineProvider.ListCollectionOrigins(
		ctx, editionID,
	)
	if err != nil {
		return err
	}

	index := make(map[string][]int64)

	for _, origin := range origins {
		encoded, err := json.Marshal(origin.Comic)
		if err != nil {
			return err
		}

		key := string(encoded)
		index[key] = append(index[key], origin.GCDID)
	}

	seen := make(map[int64]bool)

	for i := range refs {
		ref := &refs[i]

		comic := database.ComicReference{
			Series:          ref.Series,
			Number:          ref.Number,
			NumberKind:      ref.NumberKind,
			Publisher:       ref.Publisher,
			StartYear:       ref.StartYear,
			RunVolume:       ref.RunVolume,
			PublicationYear: ref.PublicationYear,
		}

		encoded, err := json.Marshal(comic)
		if err != nil {
			return err
		}

		ids := index[string(encoded)]

		if len(ids) != 1 || seen[ids[0]] {
			return fmt.Errorf("ambiguous collection origin")
		}

		seen[ids[0]] = true
		ref.GCDID = strconv.FormatInt(ids[0], 10)
	}

	return nil
}
