package omnibus

import (
	"context"
	"fmt"
	"math/bits"
	"sort"
	"strconv"
)

const CollectionArtworkSearchLimit = 8

// CollectionArtworkPage records evidence, not a verified identity.
type CollectionArtworkPage struct {
	Page           int                `json:"page"`
	TargetDistance int                `json:"targetDistance"`
	GlobalMatch    ArtworkObservation `json:"globalMatch"`
}

// CollectionArtworkResult is always a review-only location proposal.
type CollectionArtworkResult struct {
	MetronID  int                     `json:"metronId"`
	Predicted int                     `json:"predicted"`
	Checked   int                     `json:"checked"`
	Page      int                     `json:"page,omitempty"`
	Distance  int                     `json:"distance"`
	WindowGap int                     `json:"windowGap"`
	Status    string                  `json:"status"`
	Evidence  []CollectionArtworkPage `json:"evidence"`
}

// TargetDistance compares a specific reference against native
// artwork hashes without changing global acceptance thresholds.
func (m *ArtworkMatcher) TargetDistance(
	metronID int,
	hashes []string,
) (int, error) {
	if m == nil || metronID < 1 ||
		len(hashes) < 1 || len(hashes) > 13 {
		return 0, ErrLimit
	}

	var target uint64
	found := false

	for _, ref := range m.references {
		if ref.id == metronID {
			target = ref.hash
			found = true
			break
		}
	}

	if !found {
		return 0, fmt.Errorf("unknown artwork target")
	}

	best := 65

	for _, hash := range hashes {
		normalized, err := NormalizeCoverHash(hash)
		if err != nil {
			return 0, err
		}

		value, err := strconv.ParseUint(normalized, 16, 64)
		if err != nil {
			return 0, err
		}

		distance := bits.OnesCount64(value ^ target)

		if distance < best {
			best = distance
		}
	}

	return best, nil
}

// RankCollectionArtworkWindow compares the entire bounded
// search window. It never verifies an issue or publishes a boundary.
func RankCollectionArtworkWindow(
	ctx context.Context,
	matcher *ArtworkMatcher,
	loader ArtworkPageLoader,
	metronID int,
	gap NumberedGap,
) (CollectionArtworkResult, error) {
	result := CollectionArtworkResult{
		MetronID:  metronID,
		Predicted: gap.PredictedPage,
		Status:    "unresolved",
	}

	if matcher == nil || loader == nil || metronID < 1 {
		return result, fmt.Errorf("invalid recovery inputs")
	}

	if gap.PredictedPage < gap.FirstPage ||
		gap.PredictedPage > gap.LastPage ||
		gap.LastPage-gap.FirstPage > 200 {
		return result, ErrLimit
	}

	pages := NumberedGapSearchOrder(
		gap, CollectionArtworkSearchLimit,
	)

	if len(pages) == 0 {
		return result, ErrLimit
	}

	for _, page := range pages {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		img, err := loader(ctx, page)
		if err != nil {
			return result, err
		}

		hashes, err := NativeArtworkHashes(img)
		if err != nil {
			return result, err
		}

		distance, err := matcher.TargetDistance(
			metronID, hashes,
		)
		if err != nil {
			return result, err
		}

		global, err := matcher.MatchHashes(page, hashes)
		if err != nil {
			return result, err
		}

		result.Evidence = append(
			result.Evidence,
			CollectionArtworkPage{
				Page:           page,
				TargetDistance: distance,
				GlobalMatch:    global,
			},
		)

		result.Checked++
	}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	return rankCollectionArtworkEvidence(result), nil
}

func rankCollectionArtworkEvidence(
	result CollectionArtworkResult,
) CollectionArtworkResult {
	result.Status = "unresolved"
	result.Page = 0
	result.Distance = 0
	result.WindowGap = 0

	sort.Slice(result.Evidence, func(i, j int) bool {
		a, b := result.Evidence[i], result.Evidence[j]

		if a.TargetDistance == b.TargetDistance {
			return a.Page < b.Page
		}

		return a.TargetDistance < b.TargetDistance
	})

	// A single observation cannot establish a window margin.
	if len(result.Evidence) < 2 {
		return result
	}

	best := result.Evidence[0]
	second := result.Evidence[1]

	result.Distance = best.TargetDistance
	result.WindowGap = second.TargetDistance -
		best.TargetDistance

	// Experimental review-only limits.
	// These do not alter ArtworkMaxDistance or ArtworkMinGap.
	if best.TargetDistance > 18 ||
		result.WindowGap < 6 {
		return result
	}

	// Never propose a location with a conflicting
	// globally accepted artwork identity.
	if best.GlobalMatch.Accepted &&
		best.GlobalMatch.MetronID != result.MetronID {
		result.Status = "conflict"
		return result
	}

	result.Page = best.Page
	result.Status = "review_required"

	return result
}
