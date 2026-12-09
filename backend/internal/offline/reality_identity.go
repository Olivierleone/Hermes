package offline

import (
	"context"
	"fmt"
	"strings"

	"hermes/internal/database"
)

// RealityIdentityResult describes documented reality
// associations for one uniquely identified original issue.
//
// Membership does not establish a fictional date or imply
// that every story in the issue occurs in the same reality.
type RealityIdentityResult struct {
	Status    string
	IssueID   int64
	Reference database.ComicReference
	Realities []Reality
}

// validRealityReference requires explicit original issue
// identity rather than a filename or approximate series match.
func validRealityReference(
	reference database.ComicReference,
) bool {
	return strings.TrimSpace(reference.Series) != "" &&
		len(reference.Series) <= 1000 &&
		normalizeEditionNumber(reference.Number) != "" &&
		len(reference.Number) <= 100 &&
		strings.TrimSpace(reference.Publisher) != "" &&
		reference.NumberKind == "issue" &&
		reference.StartYear != nil &&
		*reference.StartYear >= 1800 &&
		*reference.StartYear <= 2199 &&
		reference.PublicationYear != nil &&
		*reference.PublicationYear >= 1800 &&
		*reference.PublicationYear <= 2199
}

// resolveRealityEdition validates a complete original issue
// identity against canonical catalog candidates.
//
// Ambiguous matches must remain unresolved even when only
// one candidate has documented reality memberships.
func resolveRealityEdition(
	reference database.ComicReference,
	candidates []Edition,
) (int64, string) {
	if !validRealityReference(reference) {
		return 0, "insufficient_identity"
	}

	if len(candidates) >= 200 {
		return 0, "candidate_limit"
	}

	matches := make(map[int64]Edition)

	for _, candidate := range candidates {
		if candidate.ID <= 0 ||
			candidate.VariantOfID != nil ||
			candidate.StartYear == nil ||
			*candidate.StartYear != *reference.StartYear ||
			normalizeEditionTitle(candidate.Series) !=
				normalizeEditionTitle(reference.Series) ||
			normalizeEditionNumber(candidate.Number) !=
				normalizeEditionNumber(reference.Number) ||
			normalizePublisher(candidate.Publisher) !=
				normalizePublisher(reference.Publisher) ||
			editionYear(candidate.Date) !=
				*reference.PublicationYear {
			continue
		}

		matches[candidate.ID] = candidate
	}

	if len(matches) == 0 {
		return 0, "missing"
	}

	if len(matches) != 1 {
		return 0, "ambiguous"
	}

	for id, candidate := range matches {
		if normalizeText(candidate.Format) == "collected edition" ||
			strings.Contains(
				normalizeEditionTitle(candidate.Series),
				"omnibus",
			) {
			return 0, "collected_edition"
		}

		return id, "matched"
	}

	return 0, "missing"
}

// findRealityEditionCandidates retrieves a bounded set
// of canonical issues with compatible series and years.
//
// Filtering occurs before the result limit to avoid
// truncating long-running comic series unnecessarily.
func (p *Provider) findRealityEditionCandidates(
	ctx context.Context,
	reference database.ComicReference,
) ([]Edition, error) {
	if !validRealityReference(reference) {
		return nil, ErrInvalidRealityQuery
	}

	title := strings.TrimSpace(reference.Series)

	alternate := "The " + title

	if strings.HasPrefix(
		strings.ToLower(title), "the ",
	) {
		alternate = title[4:]
	}

	rows, err := p.db.QueryContext(ctx, `
SELECT
    i.id,
    s.id,
    s.name,
    COALESCE(pub.name, ''),
    COALESCE(i.number, ''),
    COALESCE(i.title, ''),
    COALESCE(i.key_date, ''),
    COALESCE(s.publishing_format, ''),
    COALESCE(i.valid_isbn, ''),
    i.variant_of_id,
    s.year_began
FROM series s
JOIN issues i ON i.series_id = s.id
LEFT JOIN publishers pub ON pub.id = s.publisher_id
WHERE (
    s.name = ? COLLATE NOCASE
    OR s.name = ? COLLATE NOCASE
)
  AND s.year_began = ?
  AND s.year_began_uncertain = 0
  AND s.language_id = 25
  AND i.variant_of_id IS NULL
  AND substr(i.key_date, 1, 4) = ?
ORDER BY i.id
LIMIT 200
`, title,
		alternate,
		*reference.StartYear,
		fmt.Sprintf("%04d", *reference.PublicationYear),
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	candidates := make([]Edition, 0)

	for rows.Next() {
		var candidate Edition

		if err := rows.Scan(
			&candidate.ID,
			&candidate.SeriesID,
			&candidate.Series,
			&candidate.Publisher,
			&candidate.Number,
			&candidate.Title,
			&candidate.Date,
			&candidate.Format,
			&candidate.ISBN,
			&candidate.VariantOfID,
			&candidate.StartYear,
		); err != nil {
			return nil, err
		}

		candidates = append(candidates, candidate)
	}

	return candidates, rows.Err()
}

// ListIssueRealities retrieves documented reality memberships
// for an already identified catalog issue.
//
// This method does not infer crossovers or fictional dates.
func (p *Provider) ListIssueRealities(
	ctx context.Context,
	issueID int64,
) ([]Reality, error) {
	if issueID <= 0 {
		return nil, ErrInvalidRealityQuery
	}

	if err := p.requireRealityCatalog(ctx); err != nil {
		return nil, err
	}

	rows, err := p.db.QueryContext(ctx, `
SELECT DISTINCT
    r.id,
    r.franchise,
    r.name,
    r.designation,
    r.publication_year,
    r.publication_year_uncertain
FROM reality_issues i
JOIN reality_catalog r ON r.id = i.reality_id
WHERE i.issue_id = ?
  AND r.franchise IN ('marvel', 'dc')
ORDER BY r.franchise, r.designation, r.id
LIMIT 201
`, issueID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]Reality, 0)

	for rows.Next() {
		if len(result) >= 200 {
			return nil, fmt.Errorf(
				"issue reality membership limit exceeded",
			)
		}

		var item Reality

		if err := rows.Scan(
			&item.ID,
			&item.Franchise,
			&item.Name,
			&item.Designation,
			&item.PublicationYear,
			&item.PublicationYearUncertain,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	return result, rows.Err()
}

// ResolveIssueRealities identifies a canonical original
// issue before retrieving its documented reality associations.
//
// The offline database is read-only and the local library
// is never modified by this lookup.
func (p *Provider) ResolveIssueRealities(
	ctx context.Context,
	reference database.ComicReference,
) (RealityIdentityResult, error) {
	result := RealityIdentityResult{
		Reference: reference,
		Realities: make([]Reality, 0),
	}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	if !validRealityReference(reference) {
		result.Status = "insufficient_identity"
		return result, nil
	}

	candidates, err := p.findRealityEditionCandidates(
		ctx, reference,
	)

	if err != nil {
		return result, err
	}

	id, status := resolveRealityEdition(
		reference, candidates,
	)

	result.Status = status
	result.IssueID = id

	if status != "matched" {
		return result, nil
	}

	realities, err := p.ListIssueRealities(ctx, id)

	if err != nil {
		return result, err
	}

	result.Realities = realities

	if len(realities) == 0 {
		result.Status = "no_documented_realities"
	}

	return result, nil
}
