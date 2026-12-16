package omnibus

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func TestFingerprintsAreBoundedAndStable(t *testing.T) {
	first := image.NewRGBA(image.Rect(0, 0, 160, 240))
	second := image.NewRGBA(image.Rect(0, 0, 160, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 160; x++ {
			value := color.RGBA{R: uint8((x + y) % 180), G: 40, B: 80, A: 255}
			first.Set(x, y, value)
			second.Set(x, y, value)
		}
	}
	a := Extract(first, 1, 0)
	b := Extract(second, 1, 0)
	if len(a.LayoutFingerprint) == 0 || len(a.LayoutFingerprint) > 64 || len(a.VisualFingerprints) != 4 || len(a.ColorFingerprint) != 12 || a.VisualFingerprint == 0 {
		t.Fatal("fingerprint missing or unbounded")
	}
	if a.VisualFingerprint != b.VisualFingerprint || layoutFingerprintSimilarity(a.LayoutFingerprint[:], b.LayoutFingerprint[:]) != 1 {
		t.Fatal("fingerprint is not stable")
	}
}

func TestReferenceFingerprintCacheIsBounded(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 160, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 160; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 80, A: 255})
		}
	}
	cache := NewReferenceFingerprintCache(2)
	a := cache.GetOrBuild("a", img)
	b := cache.GetOrBuild("b", img)
	cache.GetOrBuild("c", img)
	if cache.Len() != 2 || len(a.VisualFingerprints) != 4 || len(b.ColorFingerprint) != 12 {
		t.Fatalf("reference cache was not bounded: len=%d", cache.Len())
	}
}

func TestReferenceArtworkManagerValidatesAndCachesProvenance(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 160, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 160; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 80, A: 255})
		}
	}
	var data bytes.Buffer
	if err := jpeg.Encode(&data, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	provider := StaticReferenceArtworkProvider{Items: map[string]ReferenceArtwork{
		"alpha-1": {IssueID: "alpha-1", Source: "fixture", SourceURL: "https://fixture.invalid/alpha-1", Data: data.Bytes()},
	}}
	cache := NewMemoryReferenceArtworkCache(1, 1<<20)
	manager := ReferenceArtworkManager{Provider: provider, Cache: cache, Concurrency: 1, Retries: 0}
	refs := []IssueReference{{ID: "alpha-1", Series: "Alpha", Number: "1"}}
	artwork, err := manager.Resolve(context.Background(), refs)
	if err != nil || len(artwork) != 1 || artwork[0].Algorithm != ReferenceFingerprintVersion || cache.bytes == 0 {
		t.Fatalf("reference artwork was not validated and cached: %+v %v", artwork, err)
	}
	attached := AttachReferenceArtwork(refs, artwork)
	if attached[0].ReferenceURL == "" || len(attached[0].VisualFingerprints) != 4 {
		t.Fatal("reference provenance or fingerprints were not attached")
	}
	if _, err = manager.Resolve(context.Background(), refs); err != nil {
		t.Fatal(err)
	}
}

func TestReferenceCoverSimilarityAddsTransparentEvidence(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{{
		Page:               2,
		Score:              80,
		OCRText:            "Alpha Squad #1",
		OCRConfidence:      .9,
		VisualFingerprint:  0x1234,
		VisualFingerprints: []uint64{0x1234},
	}}}, []IssueReference{{
		ID:                 "alpha-1",
		Series:             "Alpha Squad",
		Number:             "1",
		VisualFingerprint:  0x1234,
		VisualFingerprints: []uint64{0x1234},
	}})
	if len(selection.IssueProposals) != 1 || !hasEvidence(selection.IssueProposals[0].Evidence, "reference_cover_similarity") {
		t.Fatalf("reference cover evidence missing: %+v", selection.IssueProposals)
	}
}

func TestCollectionEvidenceRecordsDuplicateCandidates(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{
		{Page: 2, Score: 80, OCRText: "Alpha Squad #1", OCRConfidence: .9},
		{Page: 40, Score: 60, OCRText: "Alpha Squad #1", OCRConfidence: .6},
	}}, []IssueReference{{ID: "alpha-1", Series: "Alpha Squad", Number: "1", Position: 1}})
	seen := 0
	for _, proposal := range selection.IssueProposals {
		for _, evidence := range proposal.Evidence {
			if evidence.Kind == "collection_duplicate_candidate" {
				seen++
				break
			}
		}
	}
	if seen != 2 {
		t.Fatalf("duplicate collection evidence missing: %+v", selection.IssueProposals)
	}
}

func TestCollectionOrderConflictDemotesReviewOnly(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{
		{Page: 10, Score: 80, OCRText: "Alpha Squad #2", OCRConfidence: .9},
		{Page: 20, Score: 80, OCRText: "Alpha Squad #1", OCRConfidence: .9},
	}}, []IssueReference{
		{ID: "alpha-1", Series: "Alpha Squad", Number: "1", Position: 1},
		{ID: "alpha-2", Series: "Alpha Squad", Number: "2", Position: 2},
	})
	for _, proposal := range selection.IssueProposals {
		if proposal.Page == 20 && proposal.IssueID == "alpha-1" {
			conflict := false
			for _, evidence := range proposal.Evidence {
				conflict = conflict || evidence.Kind == "collection_order_conflict"
			}
			if proposal.State != ProposalStateAmbiguous || !conflict {
				t.Fatalf("order conflict was promoted: %+v", proposal)
			}
			return
		}
	}
	t.Fatal("expected order-conflict proposal missing")
}

func TestSeriesMatchingHandlesCorruptedCrossoverTitle(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{{
		Page:          566,
		Score:         80,
		OCRText:       "SECRETINVASION RUNAWRYSA YOUNGAVENGERS 2",
		OCRConfidence: .81,
	}}}, []IssueReference{
		{ID: "young-2", Series: "Young Avengers", Number: "2", Position: 1},
		{ID: "secret-2", Series: "Secret Invasion: Runaways/Young Avengers", Number: "2", Position: 2},
	})
	if len(selection.IssueProposals) != 1 || selection.IssueProposals[0].IssueID != "secret-2" {
		t.Fatalf("corrupted crossover title was not preferred: %+v", selection.IssueProposals)
	}
}

func TestIssueEvidenceRemainsReviewOnly(t *testing.T) {
	selection := Selection{Candidates: []Candidate{{
		Page:          12,
		Signals:       []string{"adaptive_cover"},
		OCRText:       "Marvel Comics #12",
		OCRConfidence: .91,
	}}}
	selection = FuseIssueEvidence(selection, []IssueReference{{
		ID:     "issue-12",
		Series: "Example",
		Number: "12",
	}})
	if len(selection.IssueProposals) != 1 || selection.IssueProposals[0].Status != "review_required" || selection.IssueProposals[0].State != ProposalStateAmbiguous || !selection.IssueProposals[0].ReviewRequired {
		t.Fatal("issue identity was not review-only")
	}
	if len(selection.BoundaryProposals) != 0 {
		t.Fatal("ambiguous identity created a boundary proposal")
	}
}

func TestIssueResolutionRejectsNumberingCollisionWhenSeriesIsRead(t *testing.T) {
	selection := Selection{Candidates: []Candidate{{
		Page:          5,
		Score:         78,
		OCRText:       "Alpha Squad #1",
		OCRConfidence: .9,
	}}}
	selection = FuseIssueEvidence(selection, []IssueReference{
		{ID: "alpha-1", Series: "Alpha Squad", Number: "1"},
		{ID: "beta-1", Series: "Beta Squad", Number: "1"},
	})
	if len(selection.IssueProposals) != 1 || selection.IssueProposals[0].IssueID != "alpha-1" {
		t.Fatalf("series collision was not resolved: %+v", selection.IssueProposals)
	}
}

func TestIssueResolutionKeepsVariantsAmbiguous(t *testing.T) {
	selection := Selection{Candidates: []Candidate{{
		Page:          8,
		Score:         75,
		OCRText:       "Alpha Squad #1",
		OCRConfidence: .9,
	}}}
	selection = FuseIssueEvidence(selection, []IssueReference{
		{ID: "alpha-1-a", Series: "Alpha Squad", Number: "1", VariantOfID: "alpha-1"},
		{ID: "alpha-1-b", Series: "Alpha Squad", Number: "1", VariantOfID: "alpha-1"},
	})
	if len(selection.IssueProposals) != 2 || !selection.IssueProposals[0].Ambiguous || selection.IssueProposals[0].State != ProposalStateAmbiguous {
		t.Fatalf("variant identities were forced: %+v", selection.IssueProposals)
	}
}

func TestIssueResolutionUsesNumberKindForAnnualCollision(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{{
		Page:          9,
		Score:         76,
		OCRText:       "Alpha Squad Annual #1",
		OCRConfidence: .9,
	}}}, []IssueReference{
		{ID: "alpha-issue-1", Series: "Alpha Squad", Number: "1", NumberKind: "issue"},
		{ID: "alpha-annual-1", Series: "Alpha Squad", Number: "1", NumberKind: "annual"},
	})
	if len(selection.IssueProposals) != 1 || selection.IssueProposals[0].IssueID != "alpha-annual-1" {
		t.Fatalf("number-kind collision was not resolved: %+v", selection.IssueProposals)
	}
}

func TestIssueResolutionReportsUnmatchedCoverWithoutNumber(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{{
		Page:    11,
		Score:   65,
		Signals: []string{"adaptive_cover"},
		OCRText: "promotional artwork",
	}}}, []IssueReference{{ID: "alpha-1", Series: "Alpha Squad", Number: "1"}})
	if len(selection.IssueProposals) != 1 || selection.IssueProposals[0].State != ProposalStateUnmatched || selection.IssueProposals[0].IssueID != "" {
		t.Fatalf("unmatched cover was not preserved for review: %+v", selection.IssueProposals)
	}
	if len(selection.BoundaryProposals) != 0 {
		t.Fatal("unmatched cover created an issue boundary")
	}
}

func TestIssueResolutionSupportsMultipleSeriesInOneOmnibus(t *testing.T) {
	selection := Selection{Candidates: []Candidate{
		{Page: 3, Score: 80, OCRText: "Alpha Squad #1", OCRConfidence: .9},
		{Page: 40, Score: 80, OCRText: "Beta Squad #1", OCRConfidence: .9},
	}}
	selection = FuseIssueEvidence(selection, []IssueReference{
		{ID: "alpha-1", Series: "Alpha Squad", Number: "1", Position: 1},
		{ID: "beta-1", Series: "Beta Squad", Number: "1", Position: 2},
	})
	if len(selection.IssueProposals) != 2 || selection.IssueProposals[0].IssueID != "alpha-1" || selection.IssueProposals[1].IssueID != "beta-1" {
		t.Fatalf("multiple series were not reconciled independently: %+v", selection.IssueProposals)
	}
}

func TestIssueResolutionAcceptsConcatenatedOCRAndPrefersLongestSeries(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{{
		Page:          12,
		Score:         80,
		OCRText:       "YOUNGAVENGERS PRESENTS 3",
		OCRConfidence: .9,
	}}}, []IssueReference{
		{ID: "young-avengers-3", Series: "Young Avengers", Number: "3"},
		{ID: "young-avengers-presents-3", Series: "Young Avengers Presents", Number: "3"},
	})
	if len(selection.IssueProposals) != 1 || selection.IssueProposals[0].IssueID != "young-avengers-presents-3" {
		t.Fatalf("longest concatenated title was not preferred: %+v", selection.IssueProposals)
	}
}

func TestIssueResolutionAllowsUniqueTitleOnlySpecial(t *testing.T) {
	selection := FuseIssueEvidence(Selection{Candidates: []Candidate{{
		Page:          13,
		Score:         70,
		OCRText:       "YOUNGAVENGERS SPECIAL",
		OCRConfidence: .9,
	}}}, []IssueReference{
		{ID: "young-avengers-special", Series: "Young Avengers Special", Number: "1", NumberKind: "special"},
		{ID: "young-avengers-1", Series: "Young Avengers", Number: "1"},
	})
	if len(selection.IssueProposals) != 1 || selection.IssueProposals[0].IssueID != "young-avengers-special" || !hasEvidence(selection.IssueProposals[0].Evidence, "title_only_catalog_match") {
		t.Fatalf("unique title-only special was not retained: %+v", selection.IssueProposals)
	}
}

func TestSequenceBracketAddsReviewOnlyMiddleAlternative(t *testing.T) {
	selection := Selection{Candidates: []Candidate{
		{Page: 10, Score: 70, OCRText: "Alpha #1", OCRConfidence: .9},
		{Page: 20, Score: 70, OCRText: "Alpha #3", OCRConfidence: .9},
		{Page: 15, Score: 70, OCRText: "Alpha #7", OCRConfidence: .9},
	}}
	refs := []IssueReference{
		{ID: "alpha-1", Series: "Alpha", Number: "1", Position: 1},
		{ID: "alpha-2", Series: "Alpha", Number: "2", Position: 2},
		{ID: "alpha-3", Series: "Alpha", Number: "3", Position: 3},
	}
	selection = FuseIssueEvidence(selection, refs)
	for _, proposal := range selection.IssueProposals {
		if proposal.Page == 15 && proposal.IssueID == "alpha-2" {
			if !proposal.Ambiguous || proposal.State != ProposalStateAmbiguous || !hasEvidence(proposal.Evidence, "sequence_bracket") {
				t.Fatal("sequence evidence was promoted")
			}
			return
		}
	}
	t.Fatal("sequence bracket alternative missing")
}

func TestDividerModeSuppressesOrdinaryPeaks(t *testing.T) {
	features := make([]Features, 40)
	for i := range features {
		features[i] = Features{Page: i + 1, Score: 60, DividerStrength: 0, DividerBottomWhite: 0}
	}
	for i := 0; i < 9; i++ {
		features[i*2].Divider = true
		features[i*2].DividerStrength = .9
		features[i*2].DividerBottomWhite = .02
	}
	result := Select(features)
	if len(result.Candidates) != 9 {
		t.Fatalf("unexpected divider candidate count: %d", len(result.Candidates))
	}
	for _, candidate := range result.Candidates {
		if !hasSignal(candidate.Signals, "chapter_divider") {
			t.Fatal("ordinary page survived divider mode")
		}
	}
}

func TestAdvancedFooterStrengthAloneDoesNotCreateCandidate(t *testing.T) {
	result := Select([]Features{{Page: 1, FooterStrength: .6}})
	if len(result.Candidates) != 0 {
		t.Fatal("footer calibration strength became an unbounded candidate signal")
	}
}

func TestLayoutClusterRescuesWeakCoverAndFiltersWeakAdaptive(t *testing.T) {
	var coverLayout LayoutFingerprint
	for i := range coverLayout {
		coverLayout[i] = 128
	}
	var unrelatedLayout LayoutFingerprint
	for i := range unrelatedLayout {
		unrelatedLayout[i] = 12
	}
	features := make([]Features, 30)
	for i := range features {
		features[i] = Features{Page: i + 1, Score: 59.2, LayoutFingerprint: unrelatedLayout}
	}
	features[0] = Features{Page: 1, Score: 72, LayoutFingerprint: coverLayout}
	features[1] = Features{Page: 2, Score: 58.1, LayoutFingerprint: coverLayout}
	for i := 2; i < 9; i++ {
		features[i].Score = 20
	}
	result := Select(features)
	found := map[int]bool{}
	for _, candidate := range result.Candidates {
		found[candidate.Page] = true
	}
	if !found[1] || !found[2] {
		t.Fatal("repeated cover layout did not rescue the weak cover")
	}
	if found[3] {
		t.Fatal("weak adaptive-only page was not filtered")
	}
	for _, candidate := range result.Candidates {
		if candidate.Status != "review_required" {
			t.Fatal("layout evidence promoted a proposal")
		}
	}
}

func TestIssueResolutionRanksBeforeTruncation(t *testing.T) {
	candidate := Candidate{
		Page:          12,
		Score:         80,
		OCRText:       "Alpha Squad #1",
		OCRConfidence: .9,
	}

	refs := []IssueReference{
		{ID: "weak-1", Series: "Alpha Squad", Number: "1"},
		{ID: "weak-2", Series: "Alpha Squad", Number: "1"},
		{ID: "weak-3", Series: "Alpha Squad", Number: "1"},
		{ID: "weak-4", Series: "Alpha Squad", Number: "1"},
		{ID: "strong", Series: "Alpha Squad", Number: "1", Position: 1, CollectionRole: "issue"},
	}

	proposals := proposeCandidate(candidate, refs)

	if len(proposals) != 4 {
		t.Fatalf("expected four proposals, got %d", len(proposals))
	}

	if proposals[0].IssueID != "strong" {
		t.Fatalf("strongest reference lost: %+v", proposals)
	}

	if !proposals[0].ReviewRequired {
		t.Fatal("ranking bypassed manual review")
	}
}
