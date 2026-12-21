package omnibus

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// IssueReference is an optional catalog/reference-cover record. References
// are supplied by the caller; the native scanner never reaches a network or
// writes a catalog association.
type IssueReference struct {
	GCDID           string `json:"gcdId,omitempty"`
	ID              string `json:"id"`
	Series          string `json:"series"`
	Number          string `json:"number"`
	NumberKind      string `json:"numberKind,omitempty"`
	Publisher       string `json:"publisher,omitempty"`
	StartYear       *int   `json:"startYear,omitempty"`
	RunVolume       *int   `json:"runVolume,omitempty"`
	PublicationYear *int   `json:"publicationYear,omitempty"`
	Position        int    `json:"position,omitempty"`
	VariantOfID     string `json:"variantOfId,omitempty"`
	CollectionRole  string `json:"collectionRole,omitempty"`
	ReferenceURL    string `json:"referenceUrl,omitempty"`
	// CoverHash is an optional provider-supplied perceptual hash. It is kept
	// separate from Hermes' native visual descriptors because Metron's value is
	// Python ImageHash phash (8x8/64-bit, hexadecimal).
	CoverHash          string   `json:"coverHash,omitempty"`
	CoverHashAlgorithm string   `json:"coverHashAlgorithm,omitempty"`
	LayoutFingerprint  []uint8  `json:"layoutFingerprint,omitempty"`
	VisualFingerprint  uint64   `json:"visualFingerprint,omitempty"`
	VisualFingerprints []uint64 `json:"visualFingerprints,omitempty"`
	ColorFingerprint   []uint8  `json:"colorFingerprint,omitempty"`
}

type ProposalEvidence struct {
	Kind   string  `json:"kind"`
	Detail string  `json:"detail,omitempty"`
	Weight float64 `json:"weight"`
}

type IssueProposal struct {
	Page               int     `json:"page"`
	IssueID            string  `json:"issueId,omitempty"`
	Series             string  `json:"series,omitempty"`
	Number             string  `json:"number,omitempty"`
	NumberKind         string  `json:"numberKind,omitempty"`
	Publisher          string  `json:"publisher,omitempty"`
	StartYear          *int    `json:"startYear,omitempty"`
	RunVolume          *int    `json:"runVolume,omitempty"`
	PublicationYear    *int    `json:"publicationYear,omitempty"`
	ReferenceURL       string  `json:"referenceUrl,omitempty"`
	CoverHashDistance  *int    `json:"coverHashDistance,omitempty"`
	Confidence         float64 `json:"confidence"`
	CoverConfidence    float64 `json:"coverConfidence"`
	IdentityConfidence float64 `json:"identityConfidence"`
	Ambiguous          bool    `json:"ambiguous"`
	ReviewRequired     bool    `json:"reviewRequired"`
	// Status remains review_required for API compatibility. State is the
	// evidence result and never means an identity was persisted.
	Status   string             `json:"status"`
	State    string             `json:"state"`
	Evidence []ProposalEvidence `json:"evidence,omitempty"`
}

type BoundaryProposal struct {
	IssueID            string   `json:"issueId,omitempty"`
	Page               int      `json:"anchorPage"`
	StartPage          int      `json:"startPage"`
	EndPage            *int     `json:"endPage,omitempty"`
	CoverPage          int      `json:"coverPage,omitempty"`
	AnchorKind         string   `json:"anchorKind"`
	Confidence         float64  `json:"confidence"`
	BoundaryConfidence float64  `json:"boundaryConfidence"`
	Unresolved         bool     `json:"unresolved"`
	ReviewRequired     bool     `json:"reviewRequired"`
	Status             string   `json:"status"`
	State              string   `json:"state"`
	Evidence           []string `json:"evidence"`
}

const (
	ProposalStateVerified  = "verified"
	ProposalStateProbable  = "probable"
	ProposalStateAmbiguous = "ambiguous"
	ProposalStateUnmatched = "unmatched"
	ProposalStateRejected  = "rejected"
)

var issueNumberPattern = regexp.MustCompile(`(?i)(?:#|issue\s*|no\.\s*)([0-9]{1,4}[a-z]?)`)
var isolatedNumberPattern = regexp.MustCompile(`\b([0-9]{1,4}[a-z]?)\b`)

// FuseIssueEvidence combines independent, bounded signals into review-only
// issue proposals. A number can narrow a match, but never persists or accepts
// an identity; unreadable candidates remain explicitly unmatched.
func FuseIssueEvidence(selection Selection, references []IssueReference) Selection {
	selection.IssueProposals = nil
	if len(references) == 0 {
		return selection
	}
	for _, candidate := range selection.Candidates {
		proposals := proposeCandidate(candidate, references)
		selection.IssueProposals = append(selection.IssueProposals, proposals...)
	}
	applySequenceBracketEvidence(&selection, references)
	applyNeighborEvidence(selection.IssueProposals, references)
	applyCollectionWideEvidence(&selection, references)
	if len(selection.IssueProposals) > MaxCandidates*4 {
		selection.IssueProposals = selection.IssueProposals[:MaxCandidates*4]
	}
	selection.BoundaryProposals = InferBoundaries(selection)
	return selection
}

// applyCollectionWideEvidence adds bounded, review-only context after
// per-page matching. It records duplicate identities and order conflicts, but
// never assigns an unmatched page or treats collection order as proof: real
// collected editions can contain reprints, variants and out-of-order material.
func applyCollectionWideEvidence(selection *Selection, references []IssueReference) {
	positions := make(map[string]int, len(references))
	for _, reference := range references {
		if reference.ID != "" && reference.Position > 0 {
			positions[reference.ID] = reference.Position
		}
	}
	byID := make(map[string][]int)
	for index := range selection.IssueProposals {
		proposal := &selection.IssueProposals[index]
		if proposal.IssueID != "" && proposal.State != ProposalStateUnmatched && proposal.State != ProposalStateRejected {
			byID[proposal.IssueID] = append(byID[proposal.IssueID], index)
		}
	}
	for issueID, indexes := range byID {
		if len(indexes) < 2 {
			continue
		}
		for _, index := range indexes {
			proposal := &selection.IssueProposals[index]
			proposal.Evidence = append(proposal.Evidence, ProposalEvidence{
				Kind:   "collection_duplicate_candidate",
				Detail: fmt.Sprintf("identity:%s occurrences:%d", issueID, len(indexes)),
				Weight: 0,
			})
		}
	}
	ordered := make([]int, 0, len(selection.IssueProposals))
	for index := range selection.IssueProposals {
		proposal := &selection.IssueProposals[index]
		if proposal.IssueID != "" && !proposal.Ambiguous && proposal.State != ProposalStateUnmatched && positions[proposal.IssueID] > 0 {
			ordered = append(ordered, index)
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return selection.IssueProposals[ordered[i]].Page < selection.IssueProposals[ordered[j]].Page
	})
	for _, index := range ordered {
		proposal := &selection.IssueProposals[index]
		position := positions[proposal.IssueID]
		for _, otherIndex := range ordered {
			if otherIndex == index {
				continue
			}
			other := selection.IssueProposals[otherIndex]
			if other.Page >= proposal.Page || positions[other.IssueID] <= 0 {
				continue
			}
			if positions[other.IssueID] > position {
				proposal.Evidence = append(proposal.Evidence, ProposalEvidence{
					Kind:   "collection_order_conflict",
					Detail: fmt.Sprintf("previous:%d current:%d", positions[other.IssueID], position),
					Weight: -.08,
				})
				if proposal.State == ProposalStateProbable && !hasEvidence(proposal.Evidence, "reference_cover_similarity") {
					proposal.Confidence = clamp01(proposal.Confidence - .08)
					proposal.IdentityConfidence = proposal.Confidence
					proposal.Ambiguous = true
					proposal.State = ProposalStateAmbiguous
				}
				break
			}
		}
	}
}

// applySequenceBracketEvidence adds a review-only alternative when two
// already-supported anchors bracket exactly one sourced contents position.
// It never replaces OCR evidence or accepts an identity; conflicting pages
// become ambiguous so an administrator can inspect the sequence and artwork.
func applySequenceBracketEvidence(selection *Selection, references []IssueReference) {
	positions := make(map[string]int, len(references))
	byPosition := make(map[int]IssueReference, len(references))
	for _, reference := range references {
		if reference.ID != "" && reference.Position > 0 {
			positions[reference.ID] = reference.Position
			byPosition[reference.Position] = reference
		}
	}
	byPage := make(map[int][]IssueProposal)
	for _, proposal := range selection.IssueProposals {
		byPage[proposal.Page] = append(byPage[proposal.Page], proposal)
	}
	pages := make([]int, 0, len(byPage))
	for page := range byPage {
		pages = append(pages, page)
	}
	sort.Ints(pages)
	for pageIndex, page := range pages {
		previousPage, previousPosition, previousOK := bracketAnchor(pages, byPage, positions, pageIndex, -1)
		nextPage, nextPosition, nextOK := bracketAnchor(pages, byPage, positions, pageIndex, 1)
		if !previousOK || !nextOK || nextPosition != previousPosition+2 || page <= previousPage || page >= nextPage {
			continue
		}
		middle, ok := byPosition[previousPosition+1]
		if !ok || middle.ID == "" {
			continue
		}
		already := false
		for _, proposal := range byPage[page] {
			if proposal.IssueID == middle.ID {
				already = true
				break
			}
		}
		if already {
			continue
		}
		for index := range selection.IssueProposals {
			if selection.IssueProposals[index].Page == page && selection.IssueProposals[index].IssueID != "" {
				selection.IssueProposals[index].Ambiguous = true
				selection.IssueProposals[index].State = ProposalStateAmbiguous
			}
		}
		candidate, _ := candidateForPage(selection.Candidates, page)
		selection.IssueProposals = append(selection.IssueProposals, IssueProposal{
			Page:               page,
			IssueID:            middle.ID,
			Series:             middle.Series,
			Number:             middle.Number,
			NumberKind:         middle.NumberKind,
			Publisher:          middle.Publisher,
			StartYear:          middle.StartYear,
			RunVolume:          middle.RunVolume,
			PublicationYear:    middle.PublicationYear,
			ReferenceURL:       middle.ReferenceURL,
			Confidence:         .58,
			CoverConfidence:    clamp01(candidate.Score / 100),
			IdentityConfidence: .58,
			Ambiguous:          true,
			ReviewRequired:     true,
			Status:             "review_required",
			State:              ProposalStateAmbiguous,
			Evidence:           []ProposalEvidence{{Kind: "sequence_bracket", Detail: fmt.Sprintf("positions:%d,%d", previousPosition, nextPosition), Weight: .18}},
		})
	}
}

func bracketAnchor(pages []int, byPage map[int][]IssueProposal, positions map[string]int, pageIndex, direction int) (int, int, bool) {
	for index := pageIndex + direction; index >= 0 && index < len(pages); index += direction {
		page := pages[index]
		proposals := byPage[page]
		var best *IssueProposal
		for proposalIndex := range proposals {
			proposal := &proposals[proposalIndex]
			if proposal.IssueID == "" || proposal.Ambiguous || proposal.State == ProposalStateUnmatched {
				continue
			}
			if best != nil {
				best = nil
				break
			}
			best = proposal
		}
		if best != nil {
			position := positions[best.IssueID]
			if position > 0 {
				return page, position, true
			}
		}
	}
	return 0, 0, false
}

// applyNeighborEvidence is a small, ordered prior from the sourced omnibus
// contents. It can strengthen a proposal, but never creates an identity or
// resolves an otherwise ambiguous collision.
func applyNeighborEvidence(proposals []IssueProposal, references []IssueReference) {
	positions := make(map[string]int, len(references))
	for _, reference := range references {
		if reference.ID != "" && reference.Position > 0 {
			positions[reference.ID] = reference.Position
		}
	}
	order := make([]int, len(proposals))
	for i := range proposals {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return proposals[order[i]].Page < proposals[order[j]].Page
	})
	previous := -1
	previousPosition := 0
	for _, index := range order {
		proposal := &proposals[index]
		position := positions[proposal.IssueID]
		if previous >= 0 && position > 0 && previousPosition > 0 && position == previousPosition+1 && !proposal.Ambiguous {
			const weight = .06
			proposal.Confidence = clamp01(proposal.Confidence + weight)
			proposal.IdentityConfidence = proposal.Confidence
			proposal.Evidence = append(proposal.Evidence, ProposalEvidence{Kind: "neighbor_contents_order", Detail: fmt.Sprintf("after:%d", previousPosition), Weight: weight})
		}
		if proposal.IssueID != "" && !proposal.Ambiguous && position > 0 && proposal.Confidence >= .45 {
			previous = index
			previousPosition = position
		}
	}
}

func proposeCandidate(candidate Candidate, references []IssueReference) []IssueProposal {
	text := strings.TrimSpace(candidate.OCRText)
	numbers, explicit := extractIssueNumbers(text)
	compact := normalizeRecognitionText(text)
	words := normalizeRecognitionWords(text)
	ocrConfidence := candidate.OCRConfidence
	if ocrConfidence <= 0 {
		ocrConfidence = .5
	}
	seriesMentions := seriesMentionsInText(words, references)
	numberKindMentions := numberKindMentionsInText(compact, references)
	bestSeriesRank := bestSeriesMatchRank(compact, references)
	bestSeriesCount := countBestSeriesMatches(compact, references, bestSeriesRank)
	proposals := make([]IssueProposal, 0, 4)
	for _, reference := range references {
		if reference.CollectionRole == "cover_only" {
			continue
		}
		seriesRank := seriesMatchRank(compact, reference.Series)
		if seriesMentions > 0 && seriesRank == 0 {
			continue
		}
		if bestSeriesRank > 0 && seriesRank < bestSeriesRank {
			continue
		}
		if numberKindMentions > 0 && !numberKindMentioned(compact, reference.NumberKind) {
			continue
		}
		numberMatch := containsNormalizedNumber(numbers, reference.Number)
		titleOnlyMatch := len(numbers) == 0 && bestSeriesRank > 0 && seriesRank == bestSeriesRank && bestSeriesCount == 1
		if !numberMatch && !titleOnlyMatch {
			continue
		}
		score := .36
		evidence := []ProposalEvidence{{Kind: "ocr_issue_number", Detail: reference.Number, Weight: .36}}
		if titleOnlyMatch {
			score = .28
			evidence = []ProposalEvidence{{Kind: "title_only_catalog_match", Detail: reference.Series, Weight: .28}}
		}
		if numberMatch && explicit[normalizeIssueNumber(reference.Number)] {
			score += .10
			evidence = append(evidence, ProposalEvidence{Kind: "explicit_number_marker", Weight: .10})
		}
		score += .14 * ocrConfidence
		evidence = append(evidence, ProposalEvidence{Kind: "ocr_confidence", Weight: .14 * ocrConfidence})
		series := normalizeRecognitionText(reference.Series)
		if len(series) >= 3 && seriesRank > 0 {
			score += .20
			kind := "ocr_series"
			if seriesRank < len(series)*2 {
				kind = "ocr_series_approximate"
			}
			evidence = append(evidence, ProposalEvidence{Kind: kind, Detail: reference.Series, Weight: .20})
		}
		if reference.NumberKind != "" && reference.NumberKind != "unknown" {
			if numberKindMentioned(compact, reference.NumberKind) {
				score += .05
				evidence = append(evidence, ProposalEvidence{Kind: "canonical_number_kind", Detail: reference.NumberKind, Weight: .05})
			} else {
				evidence = append(evidence, ProposalEvidence{Kind: "canonical_number_kind", Detail: reference.NumberKind, Weight: 0})
			}
		}
		if reference.Position > 0 {
			score += .04
			evidence = append(evidence, ProposalEvidence{Kind: "omnibus_contents", Detail: fmt.Sprintf("position:%d", reference.Position), Weight: .04})
		}
		if metadata := canonicalMetadataDetail(reference); metadata != "" {
			evidence = append(evidence, ProposalEvidence{Kind: "canonical_identity_metadata", Detail: metadata, Weight: 0})
		}
		if reference.VariantOfID != "" {
			evidence = append(evidence, ProposalEvidence{Kind: "variant_identity", Detail: reference.VariantOfID, Weight: 0})
		}
		if reference.CollectionRole == "issue" {
			score += .03
			evidence = append(evidence, ProposalEvidence{Kind: "catalog_issue_role", Weight: .03})
		}
		if similarity := referenceCoverSimilarity(candidate, reference); similarity > 0 {
			weight := .18 * similarity
			score += weight
			evidence = append(evidence, ProposalEvidence{Kind: "reference_cover_similarity", Detail: formatSimilarity(similarity), Weight: weight})
		}
		if len(reference.LayoutFingerprint) > 0 && candidate.LayoutFingerprint != (LayoutFingerprint{}) {
			similarity := layoutFingerprintSimilarity(candidate.LayoutFingerprint[:], reference.LayoutFingerprint)
			weight := .08 * similarity
			score += weight
			evidence = append(evidence, ProposalEvidence{Kind: "layout_fingerprint", Detail: formatSimilarity(similarity), Weight: weight})
		}
		if hasSignal(candidate.Signals, "chapter_divider") {
			score += .04
			evidence = append(evidence, ProposalEvidence{Kind: "divider_role", Weight: .04})
		}
		if hasSignal(candidate.Signals, "footer_layout") || hasSignal(candidate.Signals, "footer_color") {
			score += .02
			evidence = append(evidence, ProposalEvidence{Kind: "footer_role", Weight: .02})
		}
		if score > 1 {
			score = 1
		}
		proposals = append(proposals, IssueProposal{
			Page:               candidate.Page,
			IssueID:            reference.ID,
			Series:             reference.Series,
			Number:             reference.Number,
			NumberKind:         reference.NumberKind,
			Publisher:          reference.Publisher,
			StartYear:          reference.StartYear,
			RunVolume:          reference.RunVolume,
			PublicationYear:    reference.PublicationYear,
			ReferenceURL:       reference.ReferenceURL,
			Confidence:         score,
			CoverConfidence:    clamp01(candidate.Score / 100),
			IdentityConfidence: score,
			ReviewRequired:     true,
			Status:             "review_required",
			State:              ProposalStateProbable,
			Evidence:           evidence,
		})
	}
	sort.SliceStable(proposals, func(i, j int) bool { return proposals[i].Confidence > proposals[j].Confidence })
	if len(proposals) > 4 {
		proposals = proposals[:4]
	}
	if len(proposals) > 1 && proposals[0].Confidence-proposals[1].Confidence < .08 {
		for i := range proposals {
			proposals[i].Ambiguous = true
			proposals[i].State = ProposalStateAmbiguous
		}
	}
	if len(proposals) > 0 {
		// A readable number without title or reference-cover corroboration is
		// deliberately not promoted to probable: narrative/interview pages can
		// contain issue numbers that resemble a cover. Keep the alternatives for
		// review rather than discarding a legitimate cover.
		if !hasEvidence(proposals[0].Evidence, "ocr_series") &&
			!hasEvidence(proposals[0].Evidence, "ocr_series_approximate") &&
			!hasEvidence(proposals[0].Evidence, "reference_cover_similarity") {
			for i := range proposals {
				proposals[i].Ambiguous = true
				proposals[i].State = ProposalStateAmbiguous
			}
			return proposals
		}
		if !proposals[0].Ambiguous && proposals[0].Confidence >= .86 && hasEvidence(proposals[0].Evidence, "ocr_series") &&
			(hasEvidence(proposals[0].Evidence, "reference_cover_similarity") || hasEvidence(proposals[0].Evidence, "canonical_number_kind")) {
			proposals[0].State = ProposalStateVerified
		}
		return proposals
	}
	kind := "no_canonical_contents_match"
	if len(numbers) == 0 {
		kind = "cover_candidate_without_issue_number"
	}
	return []IssueProposal{{
		Page:            candidate.Page,
		CoverConfidence: clamp01(candidate.Score / 100),
		ReviewRequired:  true,
		Status:          "review_required",
		State:           ProposalStateUnmatched,
		Evidence:        []ProposalEvidence{{Kind: kind, Weight: 0}},
	}}
}

// InferBoundaries creates conservative, review-only anchors. It never marks
// a page verified and leaves the final segment open when no next anchor exists.
func InferBoundaries(selection Selection) []BoundaryProposal {
	byPage := make(map[int][]IssueProposal)
	for _, proposal := range selection.IssueProposals {
		byPage[proposal.Page] = append(byPage[proposal.Page], proposal)
	}
	pages := make([]int, 0, len(byPage))
	for page := range byPage {
		pages = append(pages, page)
	}
	sort.Ints(pages)
	result := make([]BoundaryProposal, 0, len(pages))
	seenIssue := make(map[string]bool)
	for index, page := range pages {
		proposals := byPage[page]
		sort.SliceStable(proposals, func(i, j int) bool { return proposals[i].Confidence > proposals[j].Confidence })
		best := proposals[0]
		if best.Ambiguous || best.State == ProposalStateUnmatched || best.State == ProposalStateRejected || best.Confidence < .45 || (best.IssueID != "" && seenIssue[best.IssueID]) {
			continue
		}
		seenIssue[best.IssueID] = true
		var end *int
		if index+1 < len(pages) {
			value := pages[index+1] - 1
			if value >= page {
				end = &value
			}
		}
		anchor := "cover_candidate"
		if candidate, ok := candidateForPage(selection.Candidates, page); ok && hasSignal(candidate.Signals, "chapter_divider") {
			anchor = "chapter_divider"
		}
		coverPage := page
		if anchor == "chapter_divider" {
			coverPage = 0
		}
		result = append(result, BoundaryProposal{
			IssueID:            best.IssueID,
			Page:               page,
			StartPage:          page,
			EndPage:            end,
			CoverPage:          coverPage,
			AnchorKind:         anchor,
			Confidence:         best.Confidence,
			BoundaryConfidence: best.Confidence,
			Unresolved:         true,
			ReviewRequired:     true,
			Status:             "review_required",
			State:              ProposalStateProbable,
			Evidence:           []string{"ocr_issue_identity_proposal", "ordered_candidate_anchors"},
		})
	}
	return result
}

func candidateForPage(candidates []Candidate, page int) (Candidate, bool) {
	for _, candidate := range candidates {
		if candidate.Page == page {
			return candidate, true
		}
	}
	return Candidate{}, false
}

func extractIssueNumbers(text string) (map[string]bool, map[string]bool) {
	numbers := make(map[string]bool)
	explicit := make(map[string]bool)
	for _, match := range issueNumberPattern.FindAllStringSubmatch(text, -1) {
		number := normalizeIssueNumber(match[1])
		numbers[number] = true
		explicit[number] = true
	}
	if len(numbers) == 0 {
		for _, match := range isolatedNumberPattern.FindAllStringSubmatch(text, -1) {
			numbers[normalizeIssueNumber(match[1])] = true
		}
	}
	return numbers, explicit
}

func containsNormalizedNumber(numbers map[string]bool, value string) bool {
	return numbers[normalizeIssueNumber(value)]
}

func normalizeIssueNumber(value string) string {
	value = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(value, "#")))
	value = strings.TrimLeft(value, "0")
	if value == "" {
		return "0"
	}
	return value
}

func normalizeRecognitionText(value string) string {
	value = strings.ToLower(strings.ReplaceAll(value, "&", "and"))
	var builder strings.Builder
	for _, runeValue := range value {
		if (runeValue >= 'a' && runeValue <= 'z') || (runeValue >= '0' && runeValue <= '9') {
			builder.WriteRune(runeValue)
		}
	}
	return builder.String()
}

func normalizeRecognitionWords(value string) string {
	value = strings.ToLower(strings.ReplaceAll(value, "&", "and"))
	var builder strings.Builder
	for _, runeValue := range value {
		if (runeValue >= 'a' && runeValue <= 'z') || (runeValue >= '0' && runeValue <= '9') {
			builder.WriteRune(runeValue)
			continue
		}
		builder.WriteRune(' ')
	}
	return strings.Join(strings.Fields(builder.String()), " ")
}

func clamp01(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func hasEvidence(evidence []ProposalEvidence, kind string) bool {
	for _, item := range evidence {
		if item.Kind == kind && item.Weight > 0 {
			return true
		}
	}
	return false
}

func numberKindMentioned(text, numberKind string) bool {
	numberKind = normalizeRecognitionText(numberKind)
	if numberKind == "" || numberKind == "unknown" {
		return false
	}
	return strings.Contains(text, numberKind)
}

func seriesMentionsInText(text string, references []IssueReference) int {
	seen := make(map[string]bool)
	for _, reference := range references {
		series := normalizeRecognitionWords(reference.Series)
		if len(series) >= 3 && containsSeriesWords(text, reference.Series) {
			seen[series] = true
		}
	}
	return len(seen)
}

func containsSeriesWords(text, series string) bool {
	text = " " + normalizeRecognitionWords(seriesProbeText(text)) + " "
	series = " " + normalizeRecognitionWords(series) + " "
	return len(strings.TrimSpace(series)) >= 3 && strings.Contains(text, series)
}

func seriesProbeText(text string) string {
	text = strings.TrimSpace(text)
	if len(text) > 180 {
		return text[:180]
	}
	return text
}

// seriesMatchRank accepts the compact title form emitted by OCR when spaces
// disappear, and a single-character OCR substitution for longer titles. A
// longer matching title wins, so "Young Avengers Presents" is not collapsed
// into the shorter "Young Avengers" series.
func seriesMatchRank(text, series string) int {
	probe := seriesProbeText(text)
	wordText := normalizeRecognitionWords(probe)
	text = normalizeRecognitionText(probe)
	compactSeries := normalizeRecognitionText(series)
	if len(compactSeries) < 3 || text == "" {
		return 0
	}
	if strings.Contains(text, compactSeries) {
		return len(compactSeries) * 2
	}
	words := strings.Fields(normalizeRecognitionWords(series))
	if len(words) > 1 {
		uniqueWords := make(map[string]bool, len(words))
		matched := 0
		exact := 0
		for _, word := range words {
			if uniqueWords[word] {
				continue
			}
			uniqueWords[word] = true
			if containsApproxTokenLimit(wordText, word, 2) {
				matched++
				if containsApproxTokenLimit(wordText, word, 0) {
					exact++
				}
			}
		}
		// One damaged long token is common in comic mastheads. Permit a
		// three-edit recovery only when all other distinctive title tokens
		// already match; this avoids treating generic interior prose as a title.
		if exact >= len(uniqueWords)-1 {
			for word := range uniqueWords {
				if !containsApproxTokenLimit(wordText, word, 2) && containsApproxTokenLimit(wordText, word, 3) {
					matched++
					break
				}
			}
		}
		if matched*100 >= len(uniqueWords)*70 {
			return len(compactSeries) + matched
		}
	}
	if len(compactSeries) < 8 {
		return 0
	}
	minimum := len(compactSeries) - 1
	maximum := len(compactSeries) + 1
	for width := minimum; width <= maximum; width++ {
		if width > len(text) {
			continue
		}
		for start := 0; start+width <= len(text); start++ {
			if boundedLevenshtein(text[start:start+width], compactSeries, 1) <= 1 {
				return len(compactSeries)
			}
		}
	}
	return 0
}

func containsApproxTokenLimit(text, token string, limit int) bool {
	if len(token) < 3 {
		return strings.Contains(text, token)
	}
	if strings.Contains(normalizeRecognitionText(text), token) {
		return true
	}
	for _, word := range strings.Fields(normalizeRecognitionWords(text)) {
		if word == token {
			return true
		}
		if absInt(len(word)-len(token)) > limit {
			continue
		}
		if boundedLevenshtein(word, token, limit) <= limit {
			return true
		}
	}
	return false
}

func bestSeriesMatchRank(text string, references []IssueReference) int {
	best := 0
	for _, reference := range references {
		if rank := seriesMatchRank(text, reference.Series); rank > best {
			best = rank
		}
	}
	return best
}

func countBestSeriesMatches(text string, references []IssueReference, best int) int {
	if best == 0 {
		return 0
	}
	count := 0
	for _, reference := range references {
		if seriesMatchRank(text, reference.Series) != best {
			continue
		}
		count++
	}
	return count
}

func boundedLevenshtein(a, b string, limit int) int {
	if absInt(len(a)-len(b)) > limit {
		return limit + 1
	}
	previous := make([]int, len(b)+1)
	current := make([]int, len(b)+1)
	for index := range previous {
		previous[index] = index
	}
	for i := 1; i <= len(a); i++ {
		current[0] = i
		rowMin := current[0]
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			current[j] = minInt(current[j-1]+1, minInt(previous[j]+1, previous[j-1]+cost))
			if current[j] < rowMin {
				rowMin = current[j]
			}
		}
		if rowMin > limit {
			return limit + 1
		}
		previous, current = current, previous
	}
	return previous[len(b)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func numberKindMentionsInText(text string, references []IssueReference) int {
	seen := make(map[string]bool)
	for _, reference := range references {
		kind := normalizeRecognitionText(reference.NumberKind)
		if kind == "" || kind == "unknown" {
			continue
		}
		if strings.Contains(text, kind) {
			seen[kind] = true
		}
	}
	return len(seen)
}

func canonicalMetadataDetail(reference IssueReference) string {
	parts := make([]string, 0, 4)
	if reference.Publisher != "" {
		parts = append(parts, "publisher:"+reference.Publisher)
	}
	if reference.StartYear != nil {
		parts = append(parts, fmt.Sprintf("start:%d", *reference.StartYear))
	}
	if reference.RunVolume != nil {
		parts = append(parts, fmt.Sprintf("volume:%d", *reference.RunVolume))
	}
	if reference.PublicationYear != nil {
		parts = append(parts, fmt.Sprintf("publication:%d", *reference.PublicationYear))
	}
	return strings.Join(parts, ",")
}

func hasSignal(signals []string, value string) bool {
	for _, signal := range signals {
		if signal == value {
			return true
		}
	}
	return false
}

func visualFingerprintSimilarity(a, b uint64) float64 {
	distance := 0
	for value := a ^ b; value != 0; value &= value - 1 {
		distance++
	}
	return 1 - float64(distance)/64
}

func layoutFingerprintSimilarity(a, b []uint8) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	length := len(a)
	if len(b) < length {
		length = len(b)
	}
	distance := 0.0
	for i := 0; i < length; i++ {
		distance += float64(absInt(int(a[i])-int(b[i]))) / 255
	}
	distance /= float64(length)
	return 1 - distance
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func formatSimilarity(value float64) string {
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", value), "0"), ".")
}
