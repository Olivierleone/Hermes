package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

type artworkCollectionSource struct {
	References  []omnibus.IssueReference
	Fingerprint string
}

func (a *API) readArtworkCollection(
	ctx context.Context,
	book database.BookRecord,
) (artworkCollectionSource, error) {
	var result artworkCollectionSource

	rows, err := a.db.QueryContext(ctx, `
        SELECT ci.position, ci.reference_json
        FROM collected_edition_issues ci
        JOIN collected_editions ce ON ce.book_id = ci.book_id
        JOIN books b ON b.id = ce.book_id
        WHERE ci.book_id = ?
          AND b.available = 1
          AND b.modified = ?
          AND b.size = ?
          AND ce.source_modified = b.modified
          AND ce.source_size = b.size
        ORDER BY ci.position
        LIMIT 2001
    `, book.ID, book.Modified, book.Size)

	if err != nil {
		return result, err
	}

	defer rows.Close()

	for rows.Next() {
		var position int
		var encoded string

		if err := rows.Scan(
			&position, &encoded,
		); err != nil {
			return artworkCollectionSource{}, err
		}

		if position != len(result.References)+1 ||
			len(encoded) > 16384 ||
			len(result.References) >=
				omnibus.MaxMetronSeriesReferences {
			return artworkCollectionSource{},
				fmt.Errorf("invalid collection contents")
		}

		var ref omnibus.IssueReference

		if err := json.Unmarshal(
			[]byte(encoded), &ref,
		); err != nil {
			return artworkCollectionSource{}, err
		}

		if ref.Series == "" ||
			ref.Number == "" ||
			ref.StartYear == nil {
			return artworkCollectionSource{},
				fmt.Errorf("incomplete collection identity")
		}

		// Collection metadata is evidence, not an
		// authoritative canonical identity mapping.
		ref.ID = ""
		ref.Position = position

		result.References = append(
			result.References, ref,
		)
	}

	if err := rows.Err(); err != nil {
		return artworkCollectionSource{}, err
	}

	if len(result.References) < 2 {
		return artworkCollectionSource{},
			fmt.Errorf("sourced collection unavailable")
	}

	if err := rows.Close(); err != nil {
		return artworkCollectionSource{}, err
	}

	if err := a.attachCollectionOrigins(
		ctx, book, result.References,
	); err != nil {
		return artworkCollectionSource{}, err
	}

	payload, err := json.Marshal(struct {
		BookID     string
		Modified   int64
		Size       int64
		Version    string
		References []omnibus.IssueReference
	}{
		BookID:     book.ID,
		Modified:   book.Modified,
		Size:       book.Size,
		Version:    omnibus.MetronCollectionResolverVersion,
		References: result.References,
	})

	if err != nil {
		return artworkCollectionSource{}, err
	}

	digest := sha256.Sum256(payload)

	result.Fingerprint = hex.EncodeToString(digest[:])

	return result, nil
}
