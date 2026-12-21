package offline

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"hermes/internal/database"
)

// EnrichmentResult describes the outcome of identifying
// one local collected edition against the offline catalog.
type EnrichmentResult struct {
	BookID       string
	Series       string
	Status       string
	Reason       string
	EditionID    int64
	WholeIssues  int
	SkippedLinks int
}

// IdentifyCollectedEdition resolves identity independently of reprint coverage.
// It reads indexed metadata only and never persists associations.
func (p *Provider) IdentifyCollectedEdition(ctx context.Context, db *sql.DB, bookID string) (EnrichmentResult, error) {
	result := EnrichmentResult{
		BookID: bookID,
		Status: "uncertain",
	}

	metadata, err := database.GetBookMetadata(db, bookID)
	if err != nil {
		return result, err
	}

	result.Series = metadata.Series

	candidates, err := p.FindCollectedEditions(
		ctx, metadata.Series, 200,
	)

	if err != nil {
		return result, err
	}

	collected := make([]Edition, 0)

	for _, candidate := range candidates {
		if strings.EqualFold(
			strings.TrimSpace(candidate.Format),
			"collected edition",
		) {
			collected = append(collected, candidate)
		}
	}

	if len(candidates) >= 200 {
		result.Reason = "candidate limit reached"
		return result, nil
	}

	if len(collected) == 0 {
		result.Status = "skipped"
		result.Reason = "no collected edition candidates"
		return result, nil
	}

	publisher := metadata.Publisher

	if strings.TrimSpace(publisher) == "" {
		publisher = inferEditionPublisher(
			EditionRequest{
				Series: metadata.Series,
				Number: metadata.Number,
				Year:   metadata.Year,
			},
			collected,
		)
	}

	resolution := ResolveEdition(
		EditionRequest{
			Series:    metadata.Series,
			Publisher: publisher,
			Number:    metadata.Number,
			Year:      metadata.Year,
		},
		collected,
	)

	// HERMES_COLLECTION_FAMILY_V1
	// Family candidates are review-only.
	if resolution.Status != "matched" {
		family := ResolveCollectionFamily(
			EditionRequest{
				Series:    metadata.Series,
				Publisher: metadata.Publisher,
				Number:    metadata.Number,
				Year:      metadata.Year,
			},
			collected,
		)

		if family.Status == "family_candidate" &&
			family.Edition != nil {
			result.Status = family.Status
			result.Reason = family.Reason
			result.EditionID = family.Edition.ID
			return result, nil
		}
	}

	result.Status = resolution.Status
	result.Reason = resolution.Reason

	if resolution.Status != "matched" ||
		resolution.Edition == nil {
		return result, nil
	}

	edition := resolution.Edition
	result.EditionID = edition.ID

	return result, nil
}

// EnrichCollectedEdition identifies and optionally saves
// original issue associations for one local archive.
//
// Uncertain identities are never automatically persisted.
// Source archives and reading progress remain untouched.
func (p *Provider) EnrichCollectedEdition(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	apply bool,
) (EnrichmentResult, error) {
	return p.enrichCollectedEdition(ctx, db, bookID, apply, 0)
}

// ConfirmCollectionFamily explicitly associates documented
// collection contents with an archive after administrator review.
// It does not verify the printing or physical page locations.
func (p *Provider) ConfirmCollectionFamily(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	editionID int64,
) (EnrichmentResult, error) {
	if editionID < 1 {
		return EnrichmentResult{}, fmt.Errorf("invalid edition")
	}
	return p.enrichCollectedEdition(ctx, db, bookID, true, editionID)
}

func (p *Provider) enrichCollectedEdition(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	apply bool,
	confirmedEditionID int64,
) (EnrichmentResult, error) {
	result, err := p.IdentifyCollectedEdition(ctx, db, bookID)
	if err != nil {
		return result, err
	}

	confirmedFamily := confirmedEditionID > 0 &&
		result.Status == "family_candidate" &&
		result.EditionID == confirmedEditionID

	if confirmedEditionID > 0 && !confirmedFamily {
		result.Status = "uncertain"
		result.Reason = "collection candidate changed"
		return result, nil
	}

	if (result.Status != "matched" && !confirmedFamily) ||
		result.EditionID < 1 {
		return result, err
	}
	edition := &Edition{ID: result.EditionID}
	metadata, err := database.GetBookMetadata(db, bookID)
	if err != nil {
		return result, err
	}

	links, err := p.ListReprints(ctx, edition.ID)

	if err != nil {
		return result, err
	}

	coverage, err := p.ListStoryCoverage(ctx, edition.ID)
	if err != nil {
		return result, err
	}

	completeStories := make(map[int64]bool)

	for _, item := range coverage {
		if item.Complete() {
			completeStories[item.IssueID] = true
		}
	}

	issues := make([]database.CollectedIssue, 0)
	seen := make(map[int64]bool)

	for _, link := range links {
		if (!link.WholeIssue && !completeStories[link.OriginIssueID]) ||
			link.StartYearUncertain ||
			link.OriginalVariant ||
			strings.EqualFold(
				strings.TrimSpace(link.Format),
				"collected edition",
			) ||
			link.StartYear == nil ||
			*link.StartYear < 1 ||
			*link.StartYear > 9999 ||
			strings.TrimSpace(link.Number) == "" ||
			normalizeEditionNumber(link.Number) == "" {
			result.SkippedLinks++
			continue
		}

		if seen[link.OriginIssueID] {
			continue
		}

		// Do not classify another collected edition
		// or a nonstandard publication as a regular issue
		// until its catalog identity has been validated.
		if strings.Contains(
			normalizeText(link.Series), "omnibus",
		) {
			result.SkippedLinks++
			continue
		}

		kind := "issue"

		if strings.HasSuffix(
			normalizeText(link.Series), " annual",
		) {
			kind = "annual"
		}

		var publicationYear *int

		if year := editionYear(link.Date); year > 0 {
			publicationYear = &year
		}

		issues = append(issues, database.CollectedIssue{
			Comic: database.ComicReference{
				Series:          link.Series,
				Number:          link.Number,
				NumberKind:      kind,
				Publisher:       link.Publisher,
				StartYear:       link.StartYear,
				PublicationYear: publicationYear,
			},
		})

		seen[link.OriginIssueID] = true
	}

	result.WholeIssues = len(issues)

	if len(issues) == 0 {
		result.Status = "uncertain"
		result.Reason = "no eligible complete issue links"
		return result, nil
	}

	input := database.CollectedEdition{
		BookID: bookID,
		Source: "Grand Comics Database " + p.Snapshot + " (whole issues or complete indexed stories)",
		Reference: fmt.Sprintf(
			"https://www.comics.org/issue/%d/",
			edition.ID,
		),
		SourceModified: metadata.SourceModified,
		SourceSize:     metadata.SourceSize,
		Issues:         issues,
	}

	if confirmedFamily {
		input.Source = "Grand Comics Database " + p.Snapshot +
			" (administrator-confirmed collection family; printing unverified)"
	}

	if err := database.ValidateCollectedEdition(input); err != nil {
		result.Status = "uncertain"
		result.Reason = err.Error()
		return result, nil
	}

	if apply {
		// Existing manually sourced contents must not be
		// silently overwritten by automatic enrichment.
		var existingSource string

		err := db.QueryRow(`
SELECT source
FROM collected_editions
WHERE book_id = ?
`, bookID).Scan(&existingSource)

		if err != nil && err != sql.ErrNoRows {
			return result, err
		}

		if err == nil {
			result.Status = "skipped"
			result.Reason = "existing collected edition contents"
			return result, nil
		}

		if err := ctx.Err(); err != nil {
			return result, err
		}

		if err := database.SaveCollectedEditionIfAbsent(
			db, input,
		); err != nil {
			return result, err
		}

		result.Status = "saved"
	} else {
		result.Status = "preview"
	}

	return result, nil
}

// inferEditionPublisher derives a missing publisher only
// when all canonical exact-title candidates agree and
// the requested volume and year resolve uniquely.
//
// Existing publisher metadata is never overwritten.
func inferEditionPublisher(
	request EditionRequest,
	candidates []Edition,
) string {
	if request.Year == nil ||
		normalizeEditionTitle(request.Series) == "" ||
		len(candidates) >= 200 {
		return ""
	}

	publishers := make(map[string]bool)

	for _, candidate := range candidates {
		if candidate.ID <= 0 ||
			candidate.VariantOfID != nil ||
			normalizeEditionTitle(candidate.Series) !=
				normalizeEditionTitle(request.Series) {
			continue
		}

		publisher := normalizePublisher(candidate.Publisher)

		if publisher == "" {
			return ""
		}

		publishers[publisher] = true
	}

	if len(publishers) != 1 {
		return ""
	}

	for publisher := range publishers {
		request.Publisher = publisher

		resolution := ResolveEdition(request, candidates)

		if resolution.Status == "matched" &&
			resolution.Edition != nil {
			return publisher
		}
	}

	return ""
}
