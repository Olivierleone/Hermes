package database

import (
	"database/sql"
	"encoding/json"
	"sort"
	"strings"
)

// RealityDiscoveryCandidate represents an original comic
// identity independently of its local storage container.
type RealityDiscoveryCandidate struct {
	Key       string
	Reference ComicReference
}

// realityCandidateReference converts local matching
// metadata into an original issue identity.
func realityCandidateReference(
	candidate ComicMatchCandidate,
) ComicReference {
	return ComicReference{
		Series:          candidate.Series,
		Number:          candidate.Number,
		Publisher:       candidate.Publisher,
		NumberKind:      candidate.NumberKind,
		StartYear:       candidate.StartYear,
		PublicationYear: candidate.PublicationYear,
	}
}

// realityDiscoveryKey constructs a stable identity key
// without relying on filenames or local archive IDs.
//
// Run and publication identity must both be established.
func realityDiscoveryKey(
	reference ComicReference,
) string {
	if reference.NumberKind != "issue" ||
		reference.StartYear == nil ||
		reference.PublicationYear == nil ||
		*reference.StartYear < 1800 ||
		*reference.StartYear > 2199 ||
		*reference.PublicationYear < 1800 ||
		*reference.PublicationYear > 2199 {
		return ""
	}

	reference.Series = normalizeComicMatchText(
		reference.Series,
	)

	reference.Number = normalizeComicMatchNumber(
		reference.Number,
	)

	reference.Publisher = normalizeComicMatchPublisher(
		reference.Publisher,
	)

	if reference.Series == "" ||
		reference.Number == "" ||
		reference.Publisher == "" ||
		len(reference.Series) > 500 ||
		len(reference.Number) > 100 ||
		len(reference.Publisher) > 200 ||
		strings.Contains(reference.Series, "omnibus") {
		return ""
	}

	// Run volume is not part of the current offline
	// reality resolver's identity contract.
	reference.RunVolume = nil

	encoded, err := json.Marshal(reference)

	if err != nil {
		return ""
	}

	return string(encoded)
}

// mergeRealityDiscoveryCandidates deduplicates original
// issues found in standalone and collected archives.
func mergeRealityDiscoveryCandidates(
	standalone []ComicMatchCandidate,
	collected collectedMatchIndex,
) []RealityDiscoveryCandidate {
	seen := make(map[string]bool)
	result := make([]RealityDiscoveryCandidate, 0)

	add := func(candidate ComicMatchCandidate) {
		reference := realityCandidateReference(candidate)

		key := realityDiscoveryKey(reference)

		if key == "" || seen[key] {
			return
		}

		seen[key] = true

		result = append(
			result,
			RealityDiscoveryCandidate{
				Key:       key,
				Reference: reference,
			},
		)
	}

	// Prefer the standalone identity when the same issue
	// also appears inside a collected edition.
	for _, candidate := range standalone {
		add(candidate)
	}

	for _, bucket := range collected {
		for _, candidate := range bucket {
			add(candidate)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Key < result[j].Key
	})

	return result
}

// LoadRealityDiscoveryCandidates loads a consistent
// snapshot of original comic identities.
//
// Both existing candidate loaders enforce current
// archive availability and comics-library restrictions.
// No source archives are opened or modified.
func LoadRealityDiscoveryCandidates(
	db *sql.DB,
) ([]RealityDiscoveryCandidate, error) {
	tx, err := db.Begin()

	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	standalone, err := loadComicMatchCandidates(tx)

	if err != nil {
		return nil, err
	}

	collected, err := loadCollectedMatchIndex(tx)

	if err != nil {
		return nil, err
	}

	result := mergeRealityDiscoveryCandidates(
		standalone, collected,
	)

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}
