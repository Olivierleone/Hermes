package omnibus

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const MaxMetronIssueCharacters = 500

type MetronCharacterReference struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type MetronCharacterDetails struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

func (p *MetronHashProvider) ListIssueCharacters(
	ctx context.Context,
	issueID int,
) ([]MetronCharacterReference, error) {
	if p == nil {
		return nil, ErrMetronDisabled
	}

	if issueID < 1 {
		return nil, fmt.Errorf("invalid Metron issue ID")
	}

	endpoint := *p.baseURL
	endpoint.Path = strings.TrimRight(
		endpoint.Path, "/",
	) + "/api/issue/" + strconv.Itoa(issueID) + "/"
	endpoint.RawQuery = ""
	endpoint.Fragment = ""

	body, err := p.getJSON(ctx, endpoint.String())
	if err != nil {
		return nil, err
	}

	var issue struct {
		ID         int                        `json:"id"`
		Characters []MetronCharacterReference `json:"characters"`
	}

	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("invalid Metron issue response")
	}

	if issue.ID != issueID {
		return nil, fmt.Errorf("Metron issue identity mismatch")
	}

	if issue.Characters == nil {
		return nil, fmt.Errorf("Metron character metadata unavailable")
	}

	if len(issue.Characters) > MaxMetronIssueCharacters {
		return nil, ErrLimit
	}

	seen := make(map[int]bool)
	result := make([]MetronCharacterReference, 0)

	for _, character := range issue.Characters {
		character.Name = strings.TrimSpace(character.Name)

		if character.ID < 1 || character.Name == "" {
			return nil, fmt.Errorf("invalid Metron character reference")
		}

		if seen[character.ID] {
			continue
		}

		seen[character.ID] = true
		result = append(result, character)
	}

	return result, nil
}

func (p *MetronHashProvider) GetCharacterDetails(
	ctx context.Context,
	characterID int,
) (MetronCharacterDetails, error) {
	var result MetronCharacterDetails

	if p == nil {
		return result, ErrMetronDisabled
	}

	if characterID < 1 {
		return result, fmt.Errorf("invalid Metron character ID")
	}

	endpoint := *p.baseURL
	endpoint.Path = strings.TrimRight(
		endpoint.Path, "/",
	) + "/api/character/" + strconv.Itoa(characterID) + "/"
	endpoint.RawQuery = ""
	endpoint.Fragment = ""

	body, err := p.getJSON(ctx, endpoint.String())
	if err != nil {
		return result, err
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return MetronCharacterDetails{},
			fmt.Errorf("invalid Metron character response")
	}

	result.Name = strings.TrimSpace(result.Name)
	result.Image = strings.TrimSpace(result.Image)

	if result.ID != characterID || result.Name == "" {
		return MetronCharacterDetails{},
			fmt.Errorf("Metron character identity mismatch")
	}

	// Artwork URLs are metadata only.
	// Do not download them with the authenticated API client.
	return result, nil
}
