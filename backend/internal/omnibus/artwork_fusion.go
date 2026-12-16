package omnibus

import (
	"fmt"
	"sort"
)

const ArtworkFusionVersion = "artwork-ocr-fusion-v1"

type ArtworkObservation struct {
	Page     int  `json:"page"`
	Accepted bool `json:"accepted"`
	MetronID int  `json:"metronId"`
	Distance int  `json:"distance"`
	Gap      int  `json:"gap"`
}

type ArtworkFusionResult struct {
	Page           int      `json:"page"`
	Status         string   `json:"status"`
	MetronID       int      `json:"metronId,omitempty"`
	OCRIssueIDs    []string `json:"ocrIssueIds,omitempty"`
	Series         string   `json:"series,omitempty"`
	Number         string   `json:"number,omitempty"`
	Distance       *int     `json:"distance,omitempty"`
	Gap            *int     `json:"gap,omitempty"`
	ReviewRequired bool     `json:"reviewRequired"`
}

func FuseArtworkAndOCR(
	pages []int,
	artwork []ArtworkObservation,
	proposals []IssueProposal,
	references []MetronSeriesReference,
) ([]ArtworkFusionResult, error) {
	if len(pages) > MaxCandidates ||
		len(artwork) > MaxCandidates ||
		len(proposals) > MaxCandidates*4 ||
		len(references) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	byID := make(map[int]MetronSeriesReference)

	for _, ref := range references {
		if ref.MetronID <= 0 {
			return nil, fmt.Errorf("invalid external reference")
		}

		if _, exists := byID[ref.MetronID]; exists {
			return nil, fmt.Errorf("duplicate external reference")
		}

		byID[ref.MetronID] = ref
	}

	byPage := make(map[int]ArtworkObservation)

	for _, obs := range artwork {
		if _, exists := byPage[obs.Page]; exists {
			return nil, fmt.Errorf("duplicate artwork observation")
		}

		byPage[obs.Page] = obs
	}

	textByPage := make(map[int][]IssueProposal)

	for _, proposal := range proposals {
		if proposal.IssueID == "" ||
			proposal.Ambiguous ||
			(proposal.State != ProposalStateProbable &&
				proposal.State != ProposalStateVerified) {
			continue
		}

		textByPage[proposal.Page] = append(
			textByPage[proposal.Page], proposal,
		)
	}

	result := make([]ArtworkFusionResult, 0, len(pages))
	seen := make(map[int]bool)

	for _, page := range pages {
		if page < 1 || page > MaxPages || seen[page] {
			return nil, fmt.Errorf("invalid candidate page")
		}

		seen[page] = true

		row := ArtworkFusionResult{
			Page:           page,
			Status:         "review",
			ReviewRequired: true,
		}

		obs, available := byPage[page]

		ref, known := byID[obs.MetronID]

		visualOK := available &&
			known &&
			obs.Accepted &&
			obs.Distance >= 0 &&
			obs.Distance <= ArtworkMaxDistance &&
			obs.Gap >= ArtworkMinGap &&
			obs.Gap <= 64-obs.Distance

		// Preserve valid artwork diagnostics.
		if available &&
			obs.Distance >= 0 &&
			obs.Distance <= 64 &&
			obs.Gap >= 0 &&
			obs.Gap <= 64-obs.Distance {
			row.Distance = &obs.Distance
			row.Gap = &obs.Gap
		}

		if visualOK {
			row.MetronID = ref.MetronID
			row.Series = ref.Series
			row.Number = ref.Number
		}

		identities := make(map[string]IssueProposal)

		for _, proposal := range textByPage[page] {
			if previous, exists := identities[proposal.IssueID]; exists {
				if normalizeRecognitionText(previous.Series) !=
					normalizeRecognitionText(proposal.Series) ||
					numberedReferenceNumber(previous.Number) !=
						numberedReferenceNumber(proposal.Number) {
					return nil, fmt.Errorf("inconsistent OCR identity")
				}
			}

			identities[proposal.IssueID] = proposal
		}

		for id := range identities {
			row.OCRIssueIDs = append(row.OCRIssueIDs, id)
		}

		sort.Strings(row.OCRIssueIDs)

		if len(identities) > 1 {
			row.Status = "conflict"
			result = append(result, row)
			continue
		}

		var text IssueProposal

		for _, proposal := range identities {
			text = proposal
		}

		textOK := len(identities) == 1

		switch {
		case visualOK && textOK:
			agrees :=
				normalizeRecognitionText(text.Series) ==
					normalizeRecognitionText(ref.Series) &&
					numberedReferenceNumber(text.Number) ==
						numberedReferenceNumber(ref.Number)

			if text.StartYear != nil && ref.StartYear > 0 &&
				*text.StartYear != ref.StartYear {
				agrees = false
			}

			if text.RunVolume != nil && ref.RunVolume > 0 &&
				*text.RunVolume != ref.RunVolume {
				agrees = false
			}

			if ref.CanonicalID != "" &&
				ref.CanonicalID != text.IssueID {
				agrees = false
			}

			if agrees {
				row.Status = "agreement"
			} else {
				row.Status = "conflict"
			}

		case visualOK:
			row.Status = "artwork_only"

		case textOK:
			row.Status = "ocr_only"
			row.Series = text.Series
			row.Number = text.Number
		}

		result = append(result, row)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Page < result[j].Page
	})

	return result, nil
}
