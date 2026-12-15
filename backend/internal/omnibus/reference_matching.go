package omnibus

import (
	"image"
)

// ReferenceCoverFingerprint is a bounded, optional descriptor for a canonical
// cover. It contains no image bytes and is safe to persist alongside a review
// manifest or keep in a bounded process cache.
type ReferenceCoverFingerprint struct {
	VisualFingerprints []uint64 `json:"visualFingerprints,omitempty"`
	LayoutFingerprint  []uint8  `json:"layoutFingerprint,omitempty"`
	ColorFingerprint   []uint8  `json:"colorFingerprint,omitempty"`
}

// BuildReferenceCoverFingerprint samples an artwork image once. Multiple
// crop descriptors make matching tolerant of border trims and scan framing;
// the color descriptor helps distinguish unrelated covers with similar dHash.
func BuildReferenceCoverFingerprint(img image.Image) ReferenceCoverFingerprint {
	features := Extract(img, 0, 0)
	return ReferenceCoverFingerprint{
		VisualFingerprints: append([]uint64(nil), features.VisualFingerprints...),
		LayoutFingerprint:  append([]uint8(nil), features.LayoutFingerprint[:]...),
		ColorFingerprint:   append([]uint8(nil), features.ColorFingerprint...),
	}
}

func referenceCoverSimilarity(candidate Candidate, reference IssueReference) float64 {
	left := candidate.VisualFingerprints
	if len(left) == 0 && candidate.VisualFingerprint != 0 {
		left = []uint64{candidate.VisualFingerprint}
	}
	right := reference.VisualFingerprints
	if len(right) == 0 && reference.VisualFingerprint != 0 {
		right = []uint64{reference.VisualFingerprint}
	}
	visual := 0.0
	for _, a := range left {
		for _, b := range right {
			if value := visualFingerprintSimilarity(a, b); value > visual {
				visual = value
			}
		}
	}
	layout := layoutFingerprintSimilarity(candidate.LayoutFingerprint[:], reference.LayoutFingerprint)
	color := colorFingerprintSimilarity(candidate.ColorFingerprint, reference.ColorFingerprint)
	if visual == 0 && layout == 0 && color == 0 {
		return 0
	}
	weight, total := 0.0, 0.0
	if visual > 0 {
		weight += visual * .60
		total += .60
	}
	if layout > 0 {
		weight += layout * .20
		total += .20
	}
	if color > 0 {
		weight += color * .20
		total += .20
	}
	return weight / total
}

func colorFingerprintSimilarity(left, right []uint8) float64 {
	if len(left) == 0 || len(right) == 0 {
		return 0
	}
	length := len(left)
	if len(right) < length {
		length = len(right)
	}
	distance := 0.0
	for i := 0; i < length; i++ {
		distance += float64(absInt(int(left[i])-int(right[i]))) / 255
	}
	return 1 - distance/float64(length)
}
