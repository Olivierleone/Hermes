package api

import (
	"context"
	"encoding/json"
	"fmt"
	"hermes/internal/omnibus"
	"strconv"
)

type analysisCatalogEvidence struct {
	Reason           string                   `json:"reason,omitempty"`
	Status           string                   `json:"status"`
	Snapshot         string                   `json:"snapshot"`
	EditionID        int64                    `json:"editionId,omitempty"`
	IssueLinks       int                      `json:"issueLinks"`
	StoryLinks       int                      `json:"storyLinks"`
	CoverOnlyLinks   int                      `json:"coverOnlyLinks"`
	UnspecifiedLinks int                      `json:"unspecifiedLinks"`
	References       []omnibus.IssueReference `json:"references,omitempty"`
}
type analysisCheckpoint struct {
	CollectionArtworkRecovery *omnibus.CollectionArtworkState   `json:"collectionArtworkRecovery,omitempty"`
	CollectionArtworkResults  []omnibus.CollectionArtworkResult `json:"collectionArtworkResults,omitempty"`

	Artwork           *omnibus.ArtworkRecognitionState `json:"artwork,omitempty"`
	ArtworkReferences []omnibus.MetronSeriesReference  `json:"artworkReferences,omitempty"`
	ArtworkFusion     []omnibus.ArtworkFusionResult    `json:"artworkFusion,omitempty"`
	ArtworkStatus     string                           `json:"artworkStatus,omitempty"`
	omnibus.ScanResult
	Numbered *omnibus.NumberedRecognitionState `json:"numbered,omitempty"`
	Catalog  *analysisCatalogEvidence          `json:"catalog,omitempty"`
}

func (a *API) analysisCatalog(ctx context.Context, book string) *analysisCatalogEvidence {
	result := &analysisCatalogEvidence{Status: "unavailable"}
	if a.offlineProvider == nil {
		return result
	}
	result.Snapshot = a.offlineProvider.Snapshot
	// Dynamic indexed edition matching in dry-run mode; no hardcoded identities
	// or selection by relationship counts. No source metadata is written here.
	edition, err := a.offlineProvider.IdentifyCollectedEdition(ctx, a.db, book)
	if err != nil {
		return result
	}
	result.Status = edition.Status
	result.Reason = edition.Reason
	if (edition.Status != "matched" &&
		edition.Status != "family_candidate") ||
		edition.EditionID < 1 {
		return result
	}
	result.EditionID = edition.EditionID
	links, err := a.offlineProvider.ListReprintEvidence(ctx, edition.EditionID)
	if err != nil {
		result.Status = "relationship_schema_unavailable"
		return result
	}
	for _, link := range links {
		switch link.Kind {
		case "issue":
			result.IssueLinks++
		case "story":
			result.StoryLinks++
		case "cover_only":
			result.CoverOnlyLinks++
		default:
			result.UnspecifiedLinks++
		}
	}
	// HERMES_FAMILY_EVIDENCE_V1
	if edition.Status == "family_candidate" {
		var source, reference string

		err := a.db.QueryRowContext(ctx, `
            SELECT ce.source, ce.reference
            FROM collected_editions ce
            JOIN books b ON b.id = ce.book_id
            WHERE ce.book_id = ?
              AND ce.source_modified = b.modified
              AND ce.source_size = b.size
              AND b.available = 1
        `, book).Scan(&source, &reference)

		expectedSource := "Grand Comics Database " +
			result.Snapshot +
			" (administrator-confirmed collection family; printing unverified)"

		expectedReference := fmt.Sprintf(
			"https://www.comics.org/issue/%d/", edition.EditionID,
		)

		if err != nil ||
			source != expectedSource ||
			reference != expectedReference {
			return result
		}

		result.Status = "family_confirmed"
		result.Reason = "Documented collection membership confirmed; exact printing unverified"
	}

	// References are read-only collected-edition metadata. They are supplied
	// to the native evidence fuser but never become verified locations.
	rows, err := a.db.QueryContext(ctx, `
SELECT ci.position,ci.reference_json,COALESCE((
    SELECT ii.id FROM issue_identities ii
    WHERE ii.reference_json=ci.reference_json
    ORDER BY ii.id LIMIT 1
),'')
FROM collected_edition_issues ci
WHERE ci.book_id=?
ORDER BY ci.position LIMIT 2000`, book)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var position int
			var encoded string
			var canonicalID string
			if rows.Scan(&position, &encoded, &canonicalID) != nil {
				continue
			}
			var reference omnibus.IssueReference
			if json.Unmarshal([]byte(encoded), &reference) != nil || reference.Series == "" || reference.Number == "" {
				continue
			}
			if canonicalID != "" {
				reference.ID = canonicalID
			} else if reference.ID == "" {
				reference.ID = strconv.Itoa(position)
			}
			reference.Position = position
			result.References = append(result.References, reference)
		}
	}
	return result
}
