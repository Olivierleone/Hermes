// Package omnibus produces reviewable evidence, never verified issue mappings.
// Thresholds originate in the owner's calibration research, not a holdout study.
package omnibus

import (
	"image"
	"math"
	"sort"
)

const DetectorVersion = "native-visual-proposals-v3"
const MaxPages = 10000
const MaxCandidates = 256

// Layout evidence is derived from the bounded border descriptor already kept
// in the scan checkpoint. It is deliberately conservative: a repeated layout
// can rescue a low visual score, but cannot replace independent contextual,
// footer or divider evidence on its own.
const (
	layoutReferenceLimit     = 96
	layoutSeedSimilarity     = 0.94
	layoutRescueSimilarity   = 0.97
	layoutRescueScoreFloor   = 55.0
	adaptiveConfidenceMargin = 1.5
)

type LayoutFingerprint [35]uint8

type Features struct {
	Page               int               `json:"page"`
	White              float64           `json:"white"`
	EdgeWhite          float64           `json:"edgeWhite"`
	Saturation         float64           `json:"saturation"`
	Score              float64           `json:"score"`
	Footer             bool              `json:"footer"`
	FooterStrength     float64           `json:"footerStrength,omitempty"`
	FooterPosition     float64           `json:"footerPosition,omitempty"`
	Divider            bool              `json:"divider"`
	DividerStrength    float64           `json:"dividerStrength,omitempty"`
	DividerBottomWhite float64           `json:"dividerBottomWhite,omitempty"`
	Landscape          bool              `json:"landscape"`
	LayoutFingerprint  LayoutFingerprint `json:"layoutFingerprint,omitempty"`
	VisualFingerprint  uint64            `json:"visualFingerprint,omitempty"`
	VisualFingerprints []uint64          `json:"visualFingerprints,omitempty"`
	ColorFingerprint   []uint8           `json:"colorFingerprint,omitempty"`
}
type Candidate struct {
	Page               int               `json:"page"`
	Signals            []string          `json:"signals"`
	Score              float64           `json:"score"`
	Prominence         float64           `json:"prominence"`
	LayoutSupport      float64           `json:"layoutSupport,omitempty"`
	Status             string            `json:"status"`
	FooterStrength     float64           `json:"footerStrength,omitempty"`
	DividerStrength    float64           `json:"dividerStrength,omitempty"`
	DividerBottomWhite float64           `json:"dividerBottomWhite,omitempty"`
	LayoutFingerprint  LayoutFingerprint `json:"layoutFingerprint,omitempty"`
	VisualFingerprint  uint64            `json:"visualFingerprint,omitempty"`
	VisualFingerprints []uint64          `json:"visualFingerprints,omitempty"`
	ColorFingerprint   []uint8           `json:"colorFingerprint,omitempty"`
	OCRText            string            `json:"ocrText,omitempty"`
	OCRConfidence      float64           `json:"ocrConfidence,omitempty"`
	OCRBackend         string            `json:"ocrBackend,omitempty"`
	OCRError           string            `json:"ocrError,omitempty"`
}
type Selection struct {
	Candidates              []Candidate        `json:"candidates"`
	Threshold               float64            `json:"threshold"`
	Truncated               bool               `json:"truncated"`
	OCRStatus               string             `json:"ocrStatus,omitempty"`
	OCRFailed               int                `json:"ocrFailed,omitempty"`
	CatalogStatus           string             `json:"catalogStatus,omitempty"`
	CatalogIssueLinks       int                `json:"catalogIssueLinks,omitempty"`
	CatalogStoryLinks       int                `json:"catalogStoryLinks,omitempty"`
	CatalogCoverOnlyLinks   int                `json:"catalogCoverOnlyLinks,omitempty"`
	CatalogUnspecifiedLinks int                `json:"catalogUnspecifiedLinks,omitempty"`
	IssueProposals          []IssueProposal    `json:"issueProposals,omitempty"`
	BoundaryProposals       []BoundaryProposal `json:"boundaryProposals,omitempty"`
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copy := append([]float64(nil), values...)
	sort.Float64s(copy)
	middle := len(copy) / 2
	if len(copy)%2 == 0 {
		return (copy[middle-1] + copy[middle]) / 2
	}
	return copy[middle]
}

// Extract samples the original decoded image once into a fixed-size descriptor.
// No source image is changed or retained. Sampling differs from prototype
// Lanczos resizing, so its accuracy must be independently calibrated.

// sampleRGBA preserves color.Color.RGBA semantics while avoiding
// interface boxing for common decoded image formats.
func sampleRGBA(img image.Image, x, y int) (uint32, uint32, uint32, uint32) {
	switch src := img.(type) {
	case *image.RGBA:
		return src.RGBAAt(x, y).RGBA()
	case *image.NRGBA:
		return src.NRGBAAt(x, y).RGBA()
	case *image.YCbCr:
		return src.YCbCrAt(x, y).RGBA()
	case *image.Gray:
		return src.GrayAt(x, y).RGBA()
	case *image.RGBA64:
		return src.RGBA64At(x, y).RGBA()
	case *image.NRGBA64:
		return src.NRGBA64At(x, y).RGBA()
	case *image.Gray16:
		return src.Gray16At(x, y).RGBA()
	default:
		return img.At(x, y).RGBA()
	}
}

func Extract(img image.Image, page int, previousWhite float64) Features {
	bounds := img.Bounds()
	result := Features{Page: page, Landscape: float64(bounds.Dx())/float64(max(1, bounds.Dy())) >= 1.10}
	if bounds.Empty() {
		return result
	}
	var pixels [240][160][3]int
	white, edgeWhite, saturated, edge, dark, red := 0, 0, 0, 0, 0, 0
	var colors [512]int
	dominant := 0
	for y := 0; y < 240; y++ {
		for x := 0; x < 160; x++ {
			r, g, b, _ := sampleRGBA(img, bounds.Min.X+x*bounds.Dx()/160, bounds.Min.Y+y*bounds.Dy()/240)
			rr, gg, bb := int(r>>8), int(g>>8), int(b>>8)
			pixels[y][x] = [3]int{rr, gg, bb}
			minimum, maximum := min(rr, gg, bb), max(rr, gg, bb)
			isWhite := minimum >= 225
			if isWhite {
				white++
			}
			if maximum-minimum >= 55 {
				saturated++
			}
			if rr >= 150 && rr-gg >= 70 && rr-bb >= 50 {
				red++
			}
			if x < 8 || x >= 152 || y < 8 || y >= 232 {
				edge++
				if isWhite {
					edgeWhite++
				}
				if maximum < 65 {
					dark++
				}
			}
			key := (rr/32)*64 + (gg/32)*8 + bb/32
			colors[key]++
			dominant = max(dominant, colors[key])
		}
	}
	result.White = float64(white) / (160 * 240)
	result.EdgeWhite = float64(edgeWhite) / float64(edge)
	result.Saturation = float64(saturated) / (160 * 240)
	result.Score = (1-result.EdgeWhite)*45 + result.Saturation*30 + previousWhite*25
	result.DividerStrength = float64(red) / (160 * 240)
	bottomWhite := 0
	for y := 144; y < 240; y++ {
		for x := 40; x < 160; x++ {
			p := pixels[y][x]
			if min(p[0], p[1], p[2]) >= 210 {
				bottomWhite++
			}
		}
	}
	result.DividerBottomWhite = float64(bottomWhite) / (120 * 96)
	result.Divider = (float64(dominant)/(160*240) >= .68 && result.Saturation >= .45) ||
		(result.DividerStrength >= .75 && result.DividerBottomWhite >= .005)
	frame := float64(dark) / float64(edge)
	footerPeak := 0.0
	footerPosition := 0
	for y := 210; y < 240; y++ {
		purple := 0
		var channels [3][144]float64
		for x := 8; x < 152; x++ {
			p := pixels[y][x]
			for c := 0; c < 3; c++ {
				channels[c][x-8] = float64(p[c])
			}
			if p[0] >= 65 && p[2] >= 65 && p[0]-p[1] >= 25 && p[2]-p[1] >= 20 {
				purple++
			}
		}
		var med [3]float64
		for c := 0; c < 3; c++ {
			sort.Float64s(channels[c][:])
			med[c] = (channels[c][71] + channels[c][72]) / 2
		}
		uniform := 0
		for x := 8; x < 152; x++ {
			p := pixels[y][x]
			if math.Max(math.Abs(float64(p[0])-med[0]), math.Max(math.Abs(float64(p[1])-med[1]), math.Abs(float64(p[2])-med[2]))) <= 38 {
				uniform++
			}
		}
		chroma := max(med[0], med[1], med[2]) - min(med[0], med[1], med[2])
		generic := float64(uniform) / 144 * math.Min(1, chroma/35)
		purpleStrength := float64(purple) / 144
		if purpleStrength > footerPeak {
			footerPeak = purpleStrength
			footerPosition = y
		}
		if (purpleStrength >= .85 && frame >= .20) || (generic >= .90 && frame >= .30) {
			result.Footer = true
		}
	}
	// The preserved .45 continuous-strip calibration remains exposed through
	// FooterStrength, but does not by itself create a candidate. This avoids
	// turning decorative lower bands into extra OCR work.
	result.FooterStrength = footerPeak
	if footerPosition > 0 {
		result.FooterPosition = float64(footerPosition) / 240
	}
	result.LayoutFingerprint = makeLayoutFingerprint(&pixels)
	result.VisualFingerprint = makeVisualFingerprint(&pixels)
	result.VisualFingerprints = makeCropVisualFingerprints(&pixels)
	result.ColorFingerprint = makeColorFingerprint(&pixels)
	return result
}

// Select keeps adaptive, contextual and layout signals independent. No minimum
// page distance is enforced: adjacent real covers must remain candidates.
func Select(features []Features) Selection {
	result := Selection{Candidates: []Candidate{}}
	dividerCount := 0
	for _, feature := range features {
		if feature.Divider && feature.DividerStrength >= .75 && feature.DividerBottomWhite >= .005 {
			dividerCount++
		}
	}
	// A dense, red divider run is characteristic of chapter-divider archives
	// such as Hickman's X-Men. In that mode retain only divider anchors; this
	// removes ordinary-page peaks without applying a global minimum distance.
	dividerMode := dividerCount >= 8
	scores := make([]float64, len(features))
	for i, f := range features {
		scores[i] = f.Score
	}
	center := median(scores)
	deviations := make([]float64, len(scores))
	for i, s := range scores {
		deviations[i] = math.Abs(s - center)
	}
	result.Threshold = math.Min(59, math.Max(30, center+5*math.Max(1, 1.4826*median(deviations))))
	// Use only the strongest bounded visual pages as layout references. This
	// keeps selection O(pages*96) for large archives and prevents a long run of
	// ordinary interior pages from teaching the detector its own template.
	references := make([]Features, 0, layoutReferenceLimit)
	for _, feature := range features {
		if feature.Landscape || feature.Score < result.Threshold || feature.LayoutFingerprint == (LayoutFingerprint{}) {
			continue
		}
		references = append(references, feature)
	}
	sort.SliceStable(references, func(i, j int) bool {
		if references[i].Score != references[j].Score {
			return references[i].Score > references[j].Score
		}
		return references[i].Page < references[j].Page
	})
	if len(references) > layoutReferenceLimit {
		references = references[:layoutReferenceLimit]
	}
	for i, f := range features {
		if f.Landscape {
			continue
		}
		if dividerMode && !(f.Divider && f.DividerStrength >= .75 && f.DividerBottomWhite >= .005) {
			continue
		}
		neighbors := []float64{}
		for j := max(0, i-8); j < min(len(features), i+9); j++ {
			if j != i && math.Abs(float64(features[j].Page-f.Page)) <= 8 {
				neighbors = append(neighbors, features[j].Score)
			}
		}
		baseline := median(neighbors)
		if len(neighbors) == 0 {
			baseline = center
		}
		prominence := f.Score - baseline
		layoutSupport := layoutSupportFor(f, references)
		signals := []string{}
		// A barely-threshold adaptive score is retained only when it has
		// repeated-cover layout support. Stronger scores remain compatible with
		// the prior detector even when a book has heterogeneous cover designs.
		adaptive := f.Score >= result.Threshold &&
			(f.Score >= result.Threshold+adaptiveConfidenceMargin || layoutSupport >= layoutSeedSimilarity)
		if adaptive {
			signals = append(signals, "adaptive_cover")
		}
		if prominence >= 12 {
			signals = append(signals, "contextual_peak")
		}
		if f.Footer {
			signals = append(signals, "footer_layout")
		}
		if f.Divider {
			signals = append(signals, "chapter_divider")
		}
		// Rescue a low-scoring cover only when it matches a repeated border/layout
		// cluster and is at least a local prominence peak. The score floor avoids
		// promoting quiet, unrelated pages solely because an archive reuses a
		// common frame.
		if f.Score < result.Threshold && f.Score >= layoutRescueScoreFloor && prominence >= 0 && layoutSupport >= layoutRescueSimilarity {
			signals = append(signals, "layout_cluster")
		}
		if len(signals) > 0 {
			result.Candidates = append(result.Candidates, Candidate{
				Page:               f.Page,
				Signals:            signals,
				Score:              f.Score,
				Prominence:         prominence,
				LayoutSupport:      layoutSupport,
				Status:             "review_required",
				FooterStrength:     f.FooterStrength,
				DividerStrength:    f.DividerStrength,
				DividerBottomWhite: f.DividerBottomWhite,
				LayoutFingerprint:  f.LayoutFingerprint,
				VisualFingerprint:  f.VisualFingerprint,
				VisualFingerprints: append([]uint64(nil), f.VisualFingerprints...),
				ColorFingerprint:   append([]uint8(nil), f.ColorFingerprint...),
			})
		}
	}
	if len(result.Candidates) > MaxCandidates {
		result.Truncated = true
		sort.SliceStable(result.Candidates, func(i, j int) bool {
			a, b := result.Candidates[i], result.Candidates[j]
			if len(a.Signals) != len(b.Signals) {
				return len(a.Signals) > len(b.Signals)
			}
			// Layout support only breaks ties among bounded review candidates; it
			// cannot outrank independent contextual or OCR evidence by itself.
			return a.Score+a.Prominence+4*a.LayoutSupport > b.Score+b.Prominence+4*b.LayoutSupport
		})
		result.Candidates = result.Candidates[:MaxCandidates]
		sort.Slice(result.Candidates, func(i, j int) bool { return result.Candidates[i].Page < result.Candidates[j].Page })
	}
	return result
}

func layoutSupportFor(feature Features, references []Features) float64 {
	if feature.LayoutFingerprint == (LayoutFingerprint{}) {
		return 0
	}
	best := 0.0
	for _, reference := range references {
		if reference.Page == feature.Page {
			continue
		}
		similarity := layoutFingerprintSimilarity(feature.LayoutFingerprint[:], reference.LayoutFingerprint[:])
		if similarity > best {
			best = similarity
		}
	}
	return best
}

func quantizeFeature(value float64) uint8 {
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	return uint8(math.Round(value * 255))
}

// makeLayoutFingerprint ports the calibrated border-only descriptor. It
// deliberately ignores the central illustration and remains compact enough
// for resumable checkpoints.
func makeLayoutFingerprint(pixels *[240][160][3]int) LayoutFingerprint {
	regions := [][4]int{
		{3, 12, 12, 148},
		{12, 210, 3, 10},
		{12, 210, 150, 157},
		{210, 222, 8, 152},
		{222, 237, 8, 152},
	}
	var result LayoutFingerprint
	position := 0
	for _, region := range regions {
		var sum [3]float64
		count := float64((region[1] - region[0]) * (region[3] - region[2]))
		for y := region[0]; y < region[1]; y++ {
			for x := region[2]; x < region[3]; x++ {
				for c := 0; c < 3; c++ {
					sum[c] += float64(pixels[y][x][c]) / 255
				}
			}
		}
		var center [3]float64
		for c := 0; c < 3; c++ {
			center[c] = sum[c] / count
			result[position] = quantizeFeature(center[c])
			position++
			deviation := 0.0
			for y := region[0]; y < region[1]; y++ {
				for x := region[2]; x < region[3]; x++ {
					deviation += math.Abs(float64(pixels[y][x][c])/255 - center[c])
				}
			}
			result[position] = quantizeFeature(deviation / count)
			position++
		}
		close := 0
		for y := region[0]; y < region[1]; y++ {
			for x := region[2]; x < region[3]; x++ {
				if math.Max(math.Abs(float64(pixels[y][x][0])/255-center[0]), math.Max(math.Abs(float64(pixels[y][x][1])/255-center[1]), math.Abs(float64(pixels[y][x][2])/255-center[2]))) <= .12 {
					close++
				}
			}
		}
		result[position] = quantizeFeature(float64(close) / count)
		position++
	}
	return result
}

// makeVisualFingerprint is a compact dHash-like descriptor used only for
// comparing against explicitly supplied reference covers.
func makeVisualFingerprint(pixels *[240][160][3]int) uint64 {
	return makeRegionVisualFingerprint(pixels, 0, 240, 0, 160)
}

func makeRegionVisualFingerprint(pixels *[240][160][3]int, top, bottom, left, right int) uint64 {
	top = max(0, min(239, top))
	bottom = max(top+1, min(240, bottom))
	left = max(0, min(159, left))
	right = max(left+2, min(160, right))
	var hash uint64
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			leftSum := 0
			rightSum := 0
			y0 := top + y*(bottom-top)/8
			y1 := top + (y+1)*(bottom-top)/8
			x0 := left + x*(right-left)/8
			x1 := left + (x+1)*(right-left)/8
			for py := y0; py < max(y0+1, y1); py++ {
				for px := x0; px < max(x0+2, x1); px++ {
					leftSum += pixels[py][px][0] + pixels[py][px][1] + pixels[py][px][2]
					rightSum += pixels[py][min(159, px+1)][0] + pixels[py][min(159, px+1)][1] + pixels[py][min(159, px+1)][2]
				}
			}
			if leftSum > rightSum {
				hash |= uint64(1) << uint(y*8+x)
			}
		}
	}
	return hash
}

func makeCropVisualFingerprints(pixels *[240][160][3]int) []uint64 {
	regions := [][4]int{{0, 240, 0, 160}, {12, 228, 8, 152}, {0, 240, 8, 152}, {12, 228, 0, 160}}
	result := make([]uint64, 0, len(regions))
	for _, region := range regions {
		result = append(result, makeRegionVisualFingerprint(pixels, region[0], region[1], region[2], region[3]))
	}
	return result
}

func makeColorFingerprint(pixels *[240][160][3]int) []uint8 {
	regions := [][4]int{{0, 120, 0, 80}, {0, 120, 80, 160}, {120, 240, 0, 80}, {120, 240, 80, 160}}
	result := make([]uint8, 0, 12)
	for _, region := range regions {
		var sums [3]int
		count := 0
		for y := region[0]; y < region[1]; y++ {
			for x := region[2]; x < region[3]; x++ {
				for c := 0; c < 3; c++ {
					sums[c] += pixels[y][x][c]
				}
				count++
			}
		}
		for c := 0; c < 3; c++ {
			result = append(result, uint8(sums[c]/max(1, count)))
		}
	}
	return result
}
