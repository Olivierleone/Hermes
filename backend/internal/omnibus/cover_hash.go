package omnibus

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
)

// MetronCoverHashAlgorithm identifies the hash format documented by Metron:
// Python ImageHash phash with the default 8x8 hash size (64 bits, 16 hex
// characters). Hermes' native visual fingerprint is intentionally not treated
// as this format.
const MetronCoverHashAlgorithm = "imagehash-phash-8x8-v1"

var ErrInvalidCoverHash = errors.New("invalid cover hash")

// CoverHashReferenceProvider is the optional hash-only provider seam. An
// implementation may use Metron or another administrator-approved source, but
// Hermes does not ship an active network client and remains offline-first.
type CoverHashReferenceProvider interface {
	SearchByCoverHash(context.Context, string, int) ([]CoverHashReference, error)
}

// NormalizeCoverHash validates and canonicalizes a provider hash without
// contacting a provider or decoding artwork. Keeping this strict prevents a
// dHash/native fingerprint from being sent to a cover_hash_near endpoint.
func NormalizeCoverHash(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) != 16 {
		return "", ErrInvalidCoverHash
	}
	if _, err := hex.DecodeString(value); err != nil {
		return "", ErrInvalidCoverHash
	}
	return value, nil
}

// CoverHashDistance returns ImageHash's Hamming distance. It is deliberately
// a comparison primitive only; Hermes does not generate a provider hash here,
// so exact Python ImageHash resampling/DCT compatibility remains explicit.
func CoverHashDistance(left, right string) (int, error) {
	a, err := NormalizeCoverHash(left)
	if err != nil {
		return 0, err
	}
	b, err := NormalizeCoverHash(right)
	if err != nil {
		return 0, err
	}
	leftBytes, _ := hex.DecodeString(a)
	rightBytes, _ := hex.DecodeString(b)
	distance := 0
	for i := range leftBytes {
		distance += bitCount8(leftBytes[i] ^ rightBytes[i])
	}
	return distance, nil
}

func bitCount8(value byte) int {
	count := 0
	for value != 0 {
		value &= value - 1
		count++
	}
	return count
}

// CoverHashReference is a hash-only, offline reference. It may point to a
// standalone local issue or a provider manifest, but it never contains image
// bytes. Verified must be set only by an existing canonical mapping; review
// proposals and omnibus-derived identities are intentionally excluded.
type CoverHashReference struct {
	CanonicalIssueID string                    `json:"canonicalIssueId"`
	GCDID            string                    `json:"gcdId,omitempty"`
	VariantOfID      string                    `json:"variantOfId,omitempty"`
	SourceBookID     string                    `json:"sourceBookId,omitempty"`
	ArchiveSHA256    string                    `json:"archiveSha256,omitempty"`
	CoverHash        string                    `json:"coverHash"`
	Algorithm        string                    `json:"algorithm"`
	Fingerprint      ReferenceCoverFingerprint `json:"fingerprint,omitempty"`
	Source           string                    `json:"source"`
	Verified         bool                      `json:"verified"`
}

// LocalCoverReference is the offline counterpart for a standalone CBZ/CBR
// whose native crop/layout/color descriptors were built locally. It supports
// matching even when no external hash exists; the same canonical/target
// exclusion rules apply.
type LocalCoverReference struct {
	CanonicalIssueID string                    `json:"canonicalIssueId"`
	VariantOfID      string                    `json:"variantOfId,omitempty"`
	SourceBookID     string                    `json:"sourceBookId"`
	ArchiveSHA256    string                    `json:"archiveSha256,omitempty"`
	SourcePage       int                       `json:"sourcePage,omitempty"`
	Fingerprint      ReferenceCoverFingerprint `json:"fingerprint"`
	Source           string                    `json:"source"`
	Verified         bool                      `json:"verified"`
}

// FilterLocalCoverReferences keeps only independently verified standalone
// references and excludes the target archive. Empty descriptors are skipped so
// a metadata-only catalog row cannot masquerade as visual evidence.
func FilterLocalCoverReferences(references []LocalCoverReference, targetBookID, targetArchiveSHA256 string) []LocalCoverReference {
	result := make([]LocalCoverReference, 0, len(references))
	for _, reference := range references {
		if !reference.Verified || reference.CanonicalIssueID == "" || reference.Source == "" || len(reference.Fingerprint.VisualFingerprints) == 0 {
			continue
		}
		if targetBookID != "" && reference.SourceBookID == targetBookID {
			continue
		}
		if targetArchiveSHA256 != "" && strings.EqualFold(reference.ArchiveSHA256, targetArchiveSHA256) {
			continue
		}
		result = append(result, reference)
	}
	return result
}

// FilterOfflineReferences removes unverified proposals and the target archive
// (by stable book ID or archive hash) before local matching. This is the
// guardrail that prevents circular validation from an omnibus's own pages.
func FilterOfflineReferences(references []CoverHashReference, targetBookID, targetArchiveSHA256 string) []CoverHashReference {
	result := make([]CoverHashReference, 0, len(references))
	for _, reference := range references {
		if !reference.Verified || reference.CanonicalIssueID == "" || reference.Source == "" {
			continue
		}
		if targetBookID != "" && reference.SourceBookID == targetBookID {
			continue
		}
		if targetArchiveSHA256 != "" && strings.EqualFold(reference.ArchiveSHA256, targetArchiveSHA256) {
			continue
		}
		hash, err := NormalizeCoverHash(reference.CoverHash)
		if err != nil || reference.Algorithm != MetronCoverHashAlgorithm {
			continue
		}
		reference.CoverHash = hash
		result = append(result, reference)
	}
	return result
}

// OfflineCoverHashIndex is a bounded in-memory index for administrator-owned
// standalone references. It is intentionally not a database migration: the
// caller supplies only verified identities and can rebuild it after a scan.
type OfflineCoverHashIndex struct {
	mu     sync.RWMutex
	limit  int
	values map[string][]CoverHashReference
	count  int
}

func NewOfflineCoverHashIndex(limit int) *OfflineCoverHashIndex {
	if limit < 1 || limit > 4096 {
		limit = 2048
	}
	return &OfflineCoverHashIndex{limit: limit, values: make(map[string][]CoverHashReference)}
}

// Add accepts only an already-filtered reference and rejects malformed hashes.
// Duplicate source/issue pairs are ignored so rescanning a library is cheap.
func (i *OfflineCoverHashIndex) Add(reference CoverHashReference) bool {
	if i == nil || !reference.Verified || reference.CanonicalIssueID == "" || reference.Source == "" {
		return false
	}
	hash, err := NormalizeCoverHash(reference.CoverHash)
	if err != nil || reference.Algorithm != MetronCoverHashAlgorithm {
		return false
	}
	reference.CoverHash = hash
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.count >= i.limit {
		return false
	}
	for _, existing := range i.values[hash] {
		if existing.CanonicalIssueID == reference.CanonicalIssueID && existing.SourceBookID == reference.SourceBookID {
			return false
		}
	}
	i.values[hash] = append(i.values[hash], reference)
	i.count++
	return true
}

// Near returns references within a caller-selected Hamming distance. The
// caller keeps the threshold explicit (Metron documents 10 as its default and
// 20 as an upper candidate search), so Hermes does not silently force matches.
func (i *OfflineCoverHashIndex) Near(hash string, maxDistance int) []CoverHashReference {
	if i == nil || maxDistance < 0 {
		return nil
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	result := make([]CoverHashReference, 0)
	for _, references := range i.values {
		for _, reference := range references {
			distance, err := CoverHashDistance(hash, reference.CoverHash)
			if err == nil && distance <= maxDistance {
				result = append(result, reference)
			}
		}
	}
	return result
}

func (i *OfflineCoverHashIndex) Len() int {
	if i == nil {
		return 0
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.count
}
