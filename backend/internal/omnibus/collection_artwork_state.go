package omnibus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const CollectionArtworkStateVersion = "collection-artwork-state-v1"

type CollectionArtworkTask struct {
	MetronID int         `json:"metronId"`
	Gap      NumberedGap `json:"gap"`
}

// CollectionArtworkState binds recovery progress to its source
// and the complete ordered reference plan.
type CollectionArtworkState struct {
	Version     string                        `json:"version"`
	Fingerprint string                        `json:"fingerprint"`
	Next        int                           `json:"next"`
	Tasks       []CollectionArtworkCheckpoint `json:"tasks"`
}

func CollectionArtworkFingerprint(
	archiveFingerprint string,
	refs []MetronSeriesReference,
	catalog []IssueReference,
	tasks []CollectionArtworkTask,
) (string, error) {
	if archiveFingerprint == "" ||
		len(catalog) == 0 ||
		len(catalog) > 2000 ||
		len(tasks) > MaxCandidates {
		return "", ErrLimit
	}

	referenceFingerprint, err := ArtworkReferenceFingerprint(refs)
	if err != nil {
		return "", err
	}

	encoded, err := json.Marshal(struct {
		Version string
		Archive string
		Artwork string
		Catalog []IssueReference
		Tasks   []CollectionArtworkTask
	}{
		CollectionArtworkStateVersion,
		archiveFingerprint,
		referenceFingerprint,
		catalog,
		tasks,
	})

	if err != nil {
		return "", err
	}

	digest := sha256.Sum256(encoded)

	return hex.EncodeToString(digest[:]), nil
}

func NewCollectionArtworkState(
	fingerprint string,
	tasks []CollectionArtworkTask,
) (*CollectionArtworkState, error) {
	state := &CollectionArtworkState{
		Version:     CollectionArtworkStateVersion,
		Fingerprint: fingerprint,
		Tasks:       make([]CollectionArtworkCheckpoint, 0, len(tasks)),
	}

	if len(tasks) > MaxCandidates {
		return nil, ErrLimit
	}

	for _, task := range tasks {
		checkpoint, err := NewCollectionArtworkCheckpoint(
			task.MetronID, task.Gap,
		)
		if err != nil {
			return nil, err
		}

		state.Tasks = append(state.Tasks, *checkpoint)
	}

	if err := state.Validate(fingerprint, tasks); err != nil {
		return nil, err
	}

	return state, nil
}

func (s *CollectionArtworkState) Validate(
	fingerprint string,
	tasks []CollectionArtworkTask,
) error {
	if s == nil ||
		s.Version != CollectionArtworkStateVersion ||
		s.Fingerprint != fingerprint ||
		len(fingerprint) != 64 ||
		len(tasks) > MaxCandidates ||
		len(s.Tasks) != len(tasks) ||
		s.Next < 0 ||
		s.Next > len(tasks) {
		return fmt.Errorf("invalid collection artwork state")
	}

	if _, err := hex.DecodeString(fingerprint); err != nil {
		return err
	}

	seen := make(map[int]bool)
	positions := make(map[int]bool)

	for i := range s.Tasks {
		checkpoint := &s.Tasks[i]
		task := tasks[i]

		if seen[task.MetronID] ||
			positions[task.Gap.Issue] ||
			task.Gap.Issue < 1 ||
			checkpoint.MetronID != task.MetronID ||
			checkpoint.Gap != task.Gap {
			return ErrLimit
		}

		seen[task.MetronID] = true
		positions[task.Gap.Issue] = true

		if err := checkpoint.Validate(); err != nil {
			return err
		}

		switch {
		case i < s.Next:
			if !checkpoint.Complete {
				return ErrLimit
			}
		case i == s.Next:
			if checkpoint.Complete {
				return ErrLimit
			}
		default:
			if checkpoint.Next != 0 ||
				checkpoint.Complete {
				return ErrLimit
			}
		}
	}

	return nil
}

func (s *CollectionArtworkState) Complete() bool {
	return s != nil && s.Next == len(s.Tasks)
}
