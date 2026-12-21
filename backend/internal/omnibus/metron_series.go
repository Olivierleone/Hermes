package omnibus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const MaxMetronSeriesReferences = 2000

// MetronSeriesReference represents external catalog evidence.
// MetronID is not a Hermes canonical issue identity.
type MetronSeriesReference struct {
	GCDID       string `json:"gcdId,omitempty"`
	MetronID    int    `json:"metronId"`
	SeriesID    int    `json:"seriesId"`
	Series      string `json:"series"`
	Number      string `json:"number"`
	StartYear   int    `json:"startYear,omitempty"`
	RunVolume   int    `json:"runVolume,omitempty"`
	CoverHash   string `json:"coverHash,omitempty"`
	CanonicalID string `json:"canonicalId,omitempty"`
	Source      string `json:"source"`
}

type metronSeriesIssue struct {
	ID        int             `json:"id"`
	Number    string          `json:"number"`
	GCDID     json.RawMessage `json:"gcd_id"`
	CoverHash string          `json:"cover_hash"`

	Series struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Volume    int    `json:"volume"`
		YearBegan int    `json:"year_began"`
	} `json:"series"`
}

// ListSeriesReferences retrieves bounded external reference
// metadata without downloading artwork or writing identities.
func (p *MetronHashProvider) ListSeriesReferences(
	ctx context.Context,
	seriesID int,
) ([]MetronSeriesReference, error) {
	if p == nil {
		return nil, ErrMetronDisabled
	}

	if seriesID < 1 {
		return nil, fmt.Errorf("invalid Metron series ID")
	}

	endpoint := *p.baseURL

	endpoint.Path = strings.TrimRight(endpoint.Path, "/") +
		"/api/series/" + strconv.Itoa(seriesID) + "/issue_list/"

	endpoint.RawQuery = ""

	var records []metronSeriesIssue

	current := &endpoint
	visited := make(map[string]bool)
	expectedCount := -1

	const maxPages = 100

	for page := 0; page < maxPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		target := current.String()

		if visited[target] {
			return nil, fmt.Errorf("Metron pagination loop")
		}

		visited[target] = true

		body, err := p.getJSON(ctx, target)
		if err != nil {
			return nil, err
		}

		var batch []metronSeriesIssue
		var next *string

		if err := json.Unmarshal(body, &batch); err != nil {
			var envelope struct {
				Results []metronSeriesIssue `json:"results"`
				Next    *string             `json:"next"`
				Count   *int                `json:"count"`
			}

			if err := json.Unmarshal(body, &envelope); err != nil {
				return nil, fmt.Errorf("invalid Metron pagination response")
			}

			batch = envelope.Results
			next = envelope.Next

			if envelope.Count != nil {
				count := *envelope.Count

				if count < 0 || count > MaxMetronSeriesReferences {
					return nil, ErrLimit
				}

				if expectedCount >= 0 && expectedCount != count {
					return nil, fmt.Errorf("Metron series count changed")
				}

				expectedCount = count
			}
		}

		if len(records)+len(batch) > MaxMetronSeriesReferences {
			return nil, ErrLimit
		}

		records = append(records, batch...)

		if next == nil || *next == "" {
			if expectedCount >= 0 && len(records) != expectedCount {
				return nil, fmt.Errorf("incomplete Metron series")
			}

			encoded, err := json.Marshal(records)
			if err != nil {
				return nil, err
			}

			return p.decodeSeriesReferences(encoded, seriesID)
		}

		if len(batch) == 0 {
			return nil, fmt.Errorf("empty Metron pagination page")
		}

		link, err := url.Parse(*next)
		if err != nil {
			return nil, fmt.Errorf("invalid Metron pagination URL")
		}

		resolved := current.ResolveReference(link)

		if resolved.Scheme != endpoint.Scheme ||
			!strings.EqualFold(resolved.Host, endpoint.Host) ||
			resolved.Path != endpoint.Path ||
			resolved.User != nil ||
			resolved.Fragment != "" {
			return nil, fmt.Errorf("unsafe Metron pagination URL")
		}

		current = resolved
	}

	return nil, ErrLimit
}

func (p *MetronHashProvider) decodeSeriesReferences(
	body []byte,
	seriesID int,
) ([]MetronSeriesReference, error) {
	var records []metronSeriesIssue

	if err := json.Unmarshal(body, &records); err != nil {
		var envelope struct {
			Results []metronSeriesIssue `json:"results"`
			Next    *string             `json:"next"`
			Count   int                 `json:"count"`
		}

		if err := json.Unmarshal(body, &envelope); err != nil {
			return nil, fmt.Errorf("invalid Metron series response")
		}

		if envelope.Next != nil && *envelope.Next != "" {
			return nil, fmt.Errorf("paginated Metron series requires continuation")
		}

		if envelope.Count > len(envelope.Results) {
			return nil, fmt.Errorf("incomplete Metron series response")
		}

		records = envelope.Results
	}

	if len(records) == 0 {
		return nil, ErrMetronInvalidResult
	}

	if len(records) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	references := make(
		[]MetronSeriesReference, 0, len(records),
	)

	seen := make(map[int]bool)

	for _, record := range records {
		number := numberedReferenceNumber(record.Number)

		if record.ID < 1 ||
			record.Series.ID != seriesID ||
			strings.TrimSpace(record.Series.Name) == "" ||
			number == "" ||
			seen[record.ID] {
			return nil, fmt.Errorf("invalid Metron series reference")
		}

		seen[record.ID] = true

		reference := MetronSeriesReference{
			MetronID:  record.ID,
			SeriesID:  record.Series.ID,
			Series:    record.Series.Name,
			Number:    number,
			StartYear: record.Series.YearBegan,
			RunVolume: record.Series.Volume,
			Source:    "metron",
		}

		if hash, err := NormalizeCoverHash(record.CoverHash); err == nil {
			reference.CoverHash = hash
		}

		gcdID := decodeMetronID(record.GCDID)
		reference.GCDID = gcdID

		if gcdID != "" && p.resolveGCDIdentity != nil {
			if canonicalID, ok := p.resolveGCDIdentity(gcdID); ok {
				reference.CanonicalID = canonicalID
			}
		}

		references = append(references, reference)
	}

	return references, nil
}
