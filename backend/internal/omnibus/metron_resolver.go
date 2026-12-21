package omnibus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const MetronCollectionResolverVersion = "metron-collection-v2"

const MaxMetronCollectionSeries = 32

type metronSeriesSearchRecord struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	YearBegan   int    `json:"year_began"`
	Volume      int    `json:"volume"`
}

type metronCollectionGroup struct {
	Series  string
	Year    int
	Volume  int
	Numbers []string
}

func (p *MetronHashProvider) searchCollectionSeries(
	ctx context.Context,
	group metronCollectionGroup,
) ([]int, error) {
	if p == nil {
		return nil, ErrMetronDisabled
	}

	endpoint := *p.baseURL

	endpoint.Path = strings.TrimRight(
		endpoint.Path, "/",
	) + "/api/series/"

	query := url.Values{}
	query.Set("name", group.Series)
	query.Set("year_began", strconv.Itoa(group.Year))

	endpoint.RawQuery = query.Encode()

	current := &endpoint

	visited := make(map[string]bool)
	seen := make(map[int]bool)

	var ids []int

	total := 0
	expected := -1

	for page := 0; page < 10; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		target := current.String()

		if visited[target] {
			return nil, fmt.Errorf("Metron series search pagination loop")
		}

		visited[target] = true

		body, err := p.getJSON(ctx, target)

		if err != nil {
			return nil, err
		}

		var envelope struct {
			Results []metronSeriesSearchRecord `json:"results"`
			Next    *string                    `json:"next"`
			Count   *int                       `json:"count"`
		}

		if err := json.Unmarshal(body, &envelope); err != nil {
			return nil, fmt.Errorf("invalid Metron series search response")
		}

		if envelope.Count == nil ||
			*envelope.Count < 0 ||
			*envelope.Count > 200 {
			return nil, ErrLimit
		}

		if expected >= 0 && expected != *envelope.Count {
			return nil, fmt.Errorf("Metron search count changed")
		}

		expected = *envelope.Count
		total += len(envelope.Results)

		if total > 200 || total > expected {
			return nil, ErrLimit
		}

		for _, row := range envelope.Results {
			if row.ID < 1 || seen[row.ID] {
				return nil, fmt.Errorf("invalid Metron series search identity")
			}

			seen[row.ID] = true

			if row.YearBegan > 0 &&
				row.YearBegan != group.Year {
				continue
			}

			if group.Volume > 0 && row.Volume > 0 &&
				row.Volume != group.Volume {
				continue
			}

			if row.Name != "" &&
				normalizeRecognitionText(row.Name) !=
					normalizeRecognitionText(group.Series) {
				continue
			}

			// The older list API may provide display_name
			// instead of separate name and volume fields.
			// Definitive metadata is checked in the issue list.
			ids = append(ids, row.ID)
		}

		if envelope.Next == nil || *envelope.Next == "" {
			if total != expected {
				return nil, fmt.Errorf("incomplete Metron series search")
			}

			if len(ids) == 0 || len(ids) > 8 {
				return nil, fmt.Errorf("unresolved Metron series search")
			}

			return ids, nil
		}

		if len(envelope.Results) == 0 {
			return nil, fmt.Errorf("empty Metron series search page")
		}

		next, err := url.Parse(*envelope.Next)

		if err != nil {
			return nil, err
		}

		resolved := current.ResolveReference(next)

		if resolved.Scheme != endpoint.Scheme ||
			!strings.EqualFold(resolved.Host, endpoint.Host) ||
			resolved.Path != endpoint.Path ||
			resolved.User != nil ||
			resolved.Fragment != "" ||
			resolved.Query().Get("name") != group.Series ||
			resolved.Query().Get("year_began") != strconv.Itoa(group.Year) {
			return nil, fmt.Errorf("unsafe Metron series search continuation")
		}

		current = resolved
	}

	return nil, ErrLimit
}

func planMetronCollection(
	contents []IssueReference,
) ([]metronCollectionGroup, error) {
	if len(contents) < 2 ||
		len(contents) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	var groups []metronCollectionGroup

	indexes := make(map[string]int)
	seen := make(map[string]bool)

	for _, issue := range contents {
		name := strings.TrimSpace(issue.Series)
		number := numberedReferenceNumber(issue.Number)

		if name == "" ||
			number == "" ||
			issue.StartYear == nil ||
			issue.RunVolume == nil ||
			*issue.StartYear < 1800 ||
			*issue.RunVolume < 1 ||
			issue.VariantOfID != "" ||
			issue.CollectionRole == "cover_only" ||
			(issue.NumberKind != "" && issue.NumberKind != "issue") {
			return nil, fmt.Errorf("unsupported collection reference")
		}

		key := fmt.Sprintf(
			"%s|%d|%d",
			normalizeRecognitionText(name),
			*issue.StartYear,
			*issue.RunVolume,
		)

		issueKey := key + "|" + number

		if seen[issueKey] {
			return nil, fmt.Errorf("duplicate collection reference")
		}

		seen[issueKey] = true

		index, exists := indexes[key]

		if !exists {
			if len(groups) >= MaxMetronCollectionSeries {
				return nil, ErrLimit
			}

			index = len(groups)
			indexes[key] = index

			groups = append(groups, metronCollectionGroup{
				Series: name,
				Year:   *issue.StartYear,
				Volume: *issue.RunVolume,
			})
		}

		groups[index].Numbers = append(
			groups[index].Numbers, number,
		)
	}

	return groups, nil
}

func matchesMetronCollectionSeries(
	refs []MetronSeriesReference,
	group metronCollectionGroup,
) bool {
	if len(refs) == 0 {
		return false
	}

	for _, ref := range refs {
		if normalizeRecognitionText(ref.Series) !=
			normalizeRecognitionText(group.Series) ||
			ref.StartYear != group.Year ||
			ref.RunVolume != group.Volume {
			return false
		}
	}

	return true
}

// ResolveCollectionArtwork resolves a complete external
// artwork manifest. It never persists issue identities.
func (p *MetronHashProvider) ResolveCollectionArtwork(
	ctx context.Context,
	contents []IssueReference,
) ([]MetronSeriesReference, error) {
	if p == nil {
		return nil, ErrMetronDisabled
	}

	return p.resolveCollectionIdentities(ctx, contents, true)
}

// ResolveCollectionIdentities resolves issue metadata without
// requiring cover hashes or constructing an artwork matcher.
func (p *MetronHashProvider) ResolveCollectionIdentities(
	ctx context.Context,
	contents []IssueReference,
) ([]MetronSeriesReference, error) {
	if p == nil {
		return nil, ErrMetronDisabled
	}

	return p.resolveCollectionIdentities(ctx, contents, false)
}

func (p *MetronHashProvider) resolveCollectionIdentities(
	ctx context.Context,
	contents []IssueReference,
	requireArtwork bool,
) ([]MetronSeriesReference, error) {
	if needsGCDCollectionBridge(contents) {
		return p.resolveGCDCollection(ctx, contents, requireArtwork)
	}

	groups, err := planMetronCollection(contents)

	if err != nil {
		return nil, err
	}

	var result []MetronSeriesReference

	for _, group := range groups {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		ids, err := p.searchCollectionSeries(ctx, group)

		if err != nil {
			return nil, err
		}

		var selected []MetronSeriesReference
		matchingSeries := 0

		for _, seriesID := range ids {
			refs, err := p.ListSeriesReferences(
				ctx, seriesID,
			)

			if err != nil {
				return nil, err
			}

			if !matchesMetronCollectionSeries(refs, group) {
				continue
			}

			matchingSeries++

			if matchingSeries > 1 {
				return nil, fmt.Errorf("ambiguous Metron series identity")
			}

			selected, err = FilterMetronCollection(
				refs, group.Numbers,
			)

			if err != nil {
				return nil, err
			}
		}

		if matchingSeries != 1 ||
			len(selected) != len(group.Numbers) {
			return nil, fmt.Errorf("incomplete Metron collection resolution")
		}

		for _, ref := range selected {
			// Keep external identities separate from
			// Hermes' canonical catalog.
			ref.CanonicalID = ""
			result = append(result, ref)
		}
	}

	if len(result) != len(contents) {
		return nil, fmt.Errorf("incomplete artwork manifest")
	}

	if requireArtwork {
		if _, err := NewArtworkMatcher(result); err != nil {
			return nil, err
		}
	}

	return result, nil
}
