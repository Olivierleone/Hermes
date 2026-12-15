package omnibus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestArtworkOCRFusionLiveFixture(t *testing.T) {
	if os.Getenv("HERMES_PHASH_VALIDATION") != "1" {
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
		"../../.validation-node/native-artwork-ocr-fusion.json",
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
