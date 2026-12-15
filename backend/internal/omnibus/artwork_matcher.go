package omnibus

import (
	"fmt"
	"image"
	"math/bits"
	"strconv"
)

const ArtworkMatcherVersion = "artwork-matcher-v1"

const (
	ArtworkMaxDistance = 10
	ArtworkMinGap      = 8
)

type indexedArtworkReference struct {
	id   int
	hash uint64
}

// ArtworkMatcher compares native adaptive artwork hashes
// with a bounded, externally supplied collection manifest.
type ArtworkMatcher struct {
	references []indexedArtworkReference
}

func NewArtworkMatcher(
	refs []MetronSeriesReference,
) (*ArtworkMatcher, error) {
	if len(refs) < 2 ||
		len(refs) > MaxMetronSeriesReferences {
		return nil, ErrLimit
	}

	matcher := &ArtworkMatcher{
		references: make(
			[]indexedArtworkReference, 0, len(refs),
		),
	}

	seen := make(map[int]bool)

	for _, ref := range refs {
		if ref.MetronID < 1 || seen[ref.MetronID] {
			return nil, fmt.Errorf(
				"invalid or duplicate artwork identity",
			)
		}

		seen[ref.MetronID] = true

		normalized, err := NormalizeCoverHash(
			ref.CoverHash,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"incomplete artwork reference manifest",
			)
		}

		hash, err := strconv.ParseUint(
			normalized, 16, 64,
		)

		if err != nil {
			return nil, ErrInvalidCoverHash
		}

		matcher.references = append(
			matcher.references,
			indexedArtworkReference{
				id:   ref.MetronID,
				hash: hash,
			},
		)
	}

	return matcher, nil
}

func (m *ArtworkMatcher) MatchHashes(
	page int,
	hashes []string,
) (ArtworkObservation, error) {
	result := ArtworkObservation{Page: page}

	if m == nil || len(m.references) < 2 {
		return result, fmt.Errorf(
			"artwork matcher unavailable",
		)
	}

	if page < 1 || page > MaxPages ||
		len(hashes) == 0 || len(hashes) > 13 {
		return result, ErrLimit
	}

	values := make([]uint64, 0, len(hashes))

	for _, hash := range hashes {
		normalized, err := NormalizeCoverHash(hash)

		if err != nil {
			return result, err
		}

		value, err := strconv.ParseUint(
			normalized, 16, 64,
		)

		if err != nil {
			return result, ErrInvalidCoverHash
		}

		values = append(values, value)
	}

	bestDistance := 65
	secondDistance := 65
	bestID := 0

	for _, ref := range m.references {
		distance := 65

		for _, hash := range values {
			d := bits.OnesCount64(hash ^ ref.hash)

			if d < distance {
				distance = d
			}
		}

		if distance < bestDistance ||
			(distance == bestDistance &&
				ref.id < bestID) {

			secondDistance = bestDistance
			bestDistance = distance
			bestID = ref.id

		} else if distance < secondDistance {
			secondDistance = distance
		}
	}

	result.MetronID = bestID
	result.Distance = bestDistance
	result.Gap = secondDistance - bestDistance

	result.Accepted =
		result.Distance <= ArtworkMaxDistance &&
			result.Gap >= ArtworkMinGap

	return result, nil
}

func (m *ArtworkMatcher) MatchImage(
	page int,
	img image.Image,
) (ArtworkObservation, error) {
	hashes, err := NativeArtworkHashes(img)

	if err != nil {
		return ArtworkObservation{}, err
	}

	return m.MatchHashes(page, hashes)
}
