package omnibus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const ArtworkRecognitionVersion = "artwork-recognition-v1"

type ArtworkRecognitionState struct {
	Version              string               `json:"version"`
	Status               string               `json:"status"`
	ReferenceFingerprint string               `json:"referenceFingerprint"`
	Next                 int                  `json:"next"`
	Observations         []ArtworkObservation `json:"observations"`
	FailedPages          []int                `json:"failedPages,omitempty"`
}

func ArtworkReferenceFingerprint(
	refs []MetronSeriesReference,
) (string, error) {
	if _, err := NewArtworkMatcher(refs); err != nil {
		return "", err
	}

	ordered := append(
		[]MetronSeriesReference(nil), refs...,
	)

	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].MetronID < ordered[j].MetronID
	})

	encoded, err := json.Marshal(ordered)

	if err != nil {
		return "", err
	}

	digest := sha256.Sum256(encoded)

	return hex.EncodeToString(digest[:]), nil
}

func NewArtworkRecognitionState(
	refs []MetronSeriesReference,
) (*ArtworkRecognitionState, error) {
	fingerprint, err := ArtworkReferenceFingerprint(refs)

	if err != nil {
		return nil, err
	}

	return &ArtworkRecognitionState{
		Version:              ArtworkRecognitionVersion,
		Status:               "pending",
		ReferenceFingerprint: fingerprint,
	}, nil
}

func (s *ArtworkRecognitionState) Validate(
	candidates []Candidate,
	fingerprint string,
) error {
	if s == nil ||
		s.Version != ArtworkRecognitionVersion ||
		s.ReferenceFingerprint != fingerprint ||
		len(candidates) > MaxCandidates ||
		s.Next < 0 ||
		s.Next > len(candidates) ||
		len(s.Observations)+len(s.FailedPages) != s.Next {
		return fmt.Errorf("invalid artwork checkpoint")
	}

	switch s.Status {
	case "pending", "processing":
		if s.Status == "pending" && s.Next != 0 {
			return fmt.Errorf("invalid pending artwork cursor")
		}

	case "complete", "partial":
		if s.Next != len(candidates) {
			return fmt.Errorf("incomplete terminal artwork state")
		}

		if s.Status == "complete" && len(s.FailedPages) != 0 {
			return fmt.Errorf("complete artwork state contains failures")
		}

		if s.Status == "partial" && len(s.FailedPages) == 0 {
			return fmt.Errorf("partial artwork state has no failures")
		}

	default:
		return fmt.Errorf("invalid artwork checkpoint status")
	}

	processed := make(map[int]bool)

	for _, observation := range s.Observations {
		if observation.Page < 1 ||
			observation.Page > MaxPages ||
			observation.MetronID < 1 ||
			observation.Distance < 0 ||
			observation.Distance > 64 ||
			observation.Gap < 0 ||
			observation.Gap > 64-observation.Distance ||
			processed[observation.Page] {
			return fmt.Errorf("invalid artwork observation")
		}

		accepted := observation.Distance <= ArtworkMaxDistance &&
			observation.Gap >= ArtworkMinGap

		if observation.Accepted != accepted {
			return fmt.Errorf("inconsistent artwork decision")
		}

		processed[observation.Page] = true
	}

	for _, page := range s.FailedPages {
		if page < 1 ||
			page > MaxPages ||
			processed[page] {
			return fmt.Errorf("invalid failed artwork page")
		}

		processed[page] = true
	}

	seen := make(map[int]bool)

	for i, candidate := range candidates {
		if candidate.Page < 1 ||
			candidate.Page > MaxPages ||
			seen[candidate.Page] {
			return fmt.Errorf("invalid artwork candidate")
		}

		seen[candidate.Page] = true

		if i < s.Next && !processed[candidate.Page] {
			return fmt.Errorf("artwork checkpoint page mismatch")
		}
	}

	return nil
}

func (s *ArtworkRecognitionState) finish(total int) {
	if s.Next != total {
		s.Status = "processing"
		return
	}

	s.Status = "complete"

	if len(s.FailedPages) > 0 {
		s.Status = "partial"
	}
}
