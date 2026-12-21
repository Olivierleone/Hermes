package omnibus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestAutomaticAcceptanceLiveFixture(t *testing.T) {
	if os.Getenv("HERMES_ACCEPTANCE_VALIDATION") != "1" {
		t.Skip("External fixture disabled")
	}

	load := func(path string, target any) {
		t.Helper()

		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		data = bytes.TrimPrefix(
			data, []byte{0xEF, 0xBB, 0xBF},
		)

		if err := json.Unmarshal(data, target); err != nil {
			t.Fatal(err)
		}
	}

	var artwork []ArtworkObservation

	var manifest []struct {
		Page   int  `json:"page"`
		Anchor bool `json:"anchor"`
	}

	var ocr struct {
		Selection Selection `json:"selection"`
	}

	var rawRefs []metronSeriesIssue

	load(
		"../../.validation-node/native-artwork-full-results.json",
		&artwork,
	)

	load(
		"../../.validation-node/artwork-full-candidates.json",
		&manifest,
	)

	load(
		"../../../.validation-node/phase2c-live-young-avengers-current.json",
		&ocr,
	)

	load(
		"../../.validation-node/young-avengers-family-issues.json",
		&rawRefs,
	)

	var refs []MetronSeriesReference

	for _, ref := range rawRefs {
		refs = append(refs, MetronSeriesReference{
			MetronID:  ref.ID,
			SeriesID:  ref.Series.ID,
			Series:    ref.Series.Name,
			Number:    ref.Number,
			StartYear: ref.Series.YearBegan,
			RunVolume: ref.Series.Volume,
			CoverHash: ref.CoverHash,
			Source:    "metron",
		})
	}

	anchors := make(map[int]bool)
	artworkAvailable := make(map[int]bool)

	for _, item := range manifest {
		if item.Anchor {
			anchors[item.Page] = true
		}
	}

	for _, item := range artwork {
		artworkAvailable[item.Page] = true
	}

	var pages []int

	for _, candidate := range ocr.Selection.Candidates {
		pages = append(pages, candidate.Page)
	}

	if len(pages) != 204 ||
		len(anchors) != 42 ||
		len(refs) != 42 {
		t.Fatal(
			"Unexpected fixture counts",
			len(pages), len(anchors), len(refs),
		)
	}

	started := time.Now()

	results, err := FuseArtworkAndOCR(
		pages,
		artwork,
		ocr.Selection.IssueProposals,
		refs,
	)

	if err != nil {
		t.Fatal(err)
	}

	// Measure the acceptance policy against cached fusion
	// evidence. These identity correspondences are experimental
	// and must never be published to the production database.

	// HERMES_FIXTURE_METADATA_ENRICHMENT
	// Experimental enrichment using collection-scoped references.
	// This is NOT independent identity validation.

	internal := make(map[string]IssueReference)
	ambiguous := make(map[string]bool)

	enriched := 0
	unresolved := 0

	for _, proposal := range ocr.Selection.IssueProposals {
		if proposal.IssueID == "" ||
			proposal.Ambiguous ||
			proposal.Series == "" ||
			proposal.Number == "" ||
			(proposal.State != ProposalStateProbable &&
				proposal.State != ProposalStateVerified) {
			continue
		}

		var matches []MetronSeriesReference

		for _, external := range refs {
			if normalizeRecognitionText(external.Series) !=
				normalizeRecognitionText(proposal.Series) {
				continue
			}

			if numberedReferenceNumber(external.Number) !=
				numberedReferenceNumber(proposal.Number) {
				continue
			}

			if external.StartYear < 1800 ||
				external.RunVolume < 1 {
				continue
			}

			if proposal.StartYear != nil &&
				*proposal.StartYear != external.StartYear {
				continue
			}

			if proposal.RunVolume != nil &&
				*proposal.RunVolume != external.RunVolume {
				continue
			}

			matches = append(matches, external)
		}

		if len(matches) != 1 {
			unresolved++
			ambiguous[proposal.IssueID] = true
			continue
		}

		match := matches[0]
		year := match.StartYear
		volume := match.RunVolume

		ref := IssueReference{
			ID:         proposal.IssueID,
			Series:     match.Series,
			Number:     match.Number,
			StartYear:  &year,
			RunVolume:  &volume,
			NumberKind: "issue",
		}

		if previous, exists := internal[ref.ID]; exists {
			if previous.Series != ref.Series ||
				previous.Number != ref.Number ||
				*previous.StartYear != year ||
				*previous.RunVolume != volume {
				ambiguous[ref.ID] = true
			}
		} else {
			internal[ref.ID] = ref
		}

		enriched++
	}

	for id := range ambiguous {
		delete(internal, id)
	}

	fmt.Println("\n========== FIXTURE METADATA ENRICHMENT ==========")
	fmt.Printf("Enriched proposal observations: %d\n", enriched)
	fmt.Printf("Unresolved proposal observations: %d\n", unresolved)
	fmt.Printf("Ambiguous fixture identities: %d\n", len(ambiguous))
	fmt.Printf("Unique enriched references: %d\n", len(internal))
	fmt.Println("Independent identity validation: false")

	acceptanceStarted := time.Now()

	canonical, err := ResolveAcceptanceCanonicalIDs(
		refs, internal,
	)

	if err != nil {
		t.Fatal(err)
	}

	decisions, err := EvaluateAutomaticAcceptance(
		results, canonical, 1018,
	)

	if err != nil {
		t.Fatal(err)
	}

	acceptedAnchors := 0
	acceptedNonAnchors := 0
	secondary := 0
	review := 0
	reasons := make(map[string]int)

	fmt.Println("\n========== SHADOW ACCEPTANCE DECISIONS ==========")

	for _, decision := range decisions {
		reasons[decision.Reason]++

		switch decision.Status {
		case AcceptanceCandidate:
			if anchors[decision.Page] {
				acceptedAnchors++
			} else {
				acceptedNonAnchors++
			}

			fmt.Printf(
				"CANDIDATE | Page %04d | Metron %d | Issue %s | Anchor=%t\n",
				decision.Page,
				decision.MetronID,
				decision.IssueID,
				anchors[decision.Page],
			)

		case AcceptanceSecondary:
			secondary++

		default:
			review++
		}
	}

	fmt.Println("\n========== ACCEPTANCE BENCHMARK ==========")
	fmt.Printf("Archive pages: 1018\n")
	fmt.Printf("Expected cover anchors: 42\n")
	fmt.Printf("Recognition observations: %d\n", len(results))
	fmt.Printf("Reconstructed internal references: %d\n", len(internal))
	fmt.Printf("Resolved identity correspondences: %d\n", len(canonical))
	fmt.Printf("Accepted cover locations: %d/42\n", acceptedAnchors)
	fmt.Printf("Accepted non-cover locations: %d/162\n", acceptedNonAnchors)
	fmt.Printf("Secondary analysis observations: %d\n", secondary)
	fmt.Printf("Manual review observations: %d\n", review)

	fmt.Printf(
		"Provisional cover acceptance coverage: %.2f%%\n",
		float64(acceptedAnchors)/42*100,
	)

	totalAccepted := acceptedAnchors + acceptedNonAnchors

	if totalAccepted > 0 {
		fmt.Printf(
			"Accepted location precision: %.2f%%\n",
			float64(acceptedAnchors)/float64(totalAccepted)*100,
		)
	} else {
		fmt.Println("Accepted location precision: unavailable")
	}

	fmt.Printf(
		"Acceptance evaluation time: %.3fms\n",
		float64(time.Since(acceptanceStarted).Microseconds())/1000,
	)

	fmt.Println("\nDecision reasons:")

	for reason, count := range reasons {
		fmt.Printf("%s: %d\n", reason, count)
	}

	report := map[string]any{
		"archivePages":                  1018,
		"expectedAnchors":               42,
		"internalReferences":            len(internal),
		"resolvedIdentities":            len(canonical),
		"acceptedAnchors":               acceptedAnchors,
		"acceptedNonAnchors":            acceptedNonAnchors,
		"secondary":                     secondary,
		"review":                        review,
		"reasons":                       reasons,
		"decisions":                     decisions,
		"mode":                          "experimental_cached_evidence",
		"independentIdentityValidation": false,
	}

	reportData, err := json.MarshalIndent(report, "", "  ")

	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		"../../../.validation-node/young-avengers-acceptance-v2.json",
		reportData,
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if acceptedNonAnchors != 0 {
		t.Error("Acceptance policy selected non-cover locations")
	}

	anchorCounts := make(map[string]int)
	nonAnchorCounts := make(map[string]int)

	proposedAnchors := 0
	proposedNonAnchors := 0
	missingArtwork := 0

	for _, row := range results {
		proposed := row.Status == "agreement" ||
			row.Status == "artwork_only" ||
			row.Status == "ocr_only"

		if !row.ReviewRequired {
			t.Fatal("Recognition escaped review-only mode")
		}

		if anchors[row.Page] {
			anchorCounts[row.Status]++

			if proposed {
				proposedAnchors++
			}
		} else {
			nonAnchorCounts[row.Status]++

			if proposed {
				proposedNonAnchors++
			}
		}

		if !artworkAvailable[row.Page] {
			missingArtwork++
		}

		fmt.Printf(
			"Page %04d | %-14s | Anchor=%t | Artwork=%t | %s #%s\n",
			row.Page,
			row.Status,
			anchors[row.Page],
			artworkAvailable[row.Page],
			row.Series,
			row.Number,
		)
	}

	fmt.Println("\n========== ARTWORK + OCR FUSION ==========")

	for _, status := range []string{
		"agreement",
		"artwork_only",
		"ocr_only",
		"conflict",
		"review",
	} {
		fmt.Printf(
			"%-14s | Anchors: %3d | Non-anchors: %3d\n",
			status,
			anchorCounts[status],
			nonAnchorCounts[status],
		)
	}

	fmt.Printf("Candidates evaluated: %d\n", len(results))
	fmt.Printf("Proposed anchors: %d/42\n", proposedAnchors)
	fmt.Printf("Proposed non-anchors: %d/162\n", proposedNonAnchors)
	fmt.Printf("Missing artwork observations: %d\n", missingArtwork)

	fmt.Printf(
		"Anchor proposal rate: %.2f%%\n",
		float64(proposedAnchors)/42*100,
	)

	fmt.Printf(
		"Fusion processing: %.3fms\n",
		float64(time.Since(started).Microseconds())/1000,
	)

	encoded, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		"../../.validation-node/native-artwork-ocr-fusion-acceptance-v2.json",
		encoded,
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if proposedAnchors < 36 {
		t.Error("Combined recognition below previous baseline")
	}

	if proposedNonAnchors != 0 {
		t.Error("Unexpected non-anchor proposals")
	}
}
