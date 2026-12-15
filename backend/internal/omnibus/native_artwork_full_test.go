package omnibus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"sort"
	"testing"
	"time"
)

func TestNativeArtworkFullCandidates(t *testing.T) {
	if os.Getenv("HERMES_PHASH_VALIDATION") != "1" {
		t.Skip("External validation fixtures disabled")
	}

	var fixtures []struct {
		Page   int    `json:"page"`
		File   string `json:"file"`
		Anchor bool   `json:"anchor"`
	}

	var refs []struct {
		ID        int    `json:"id"`
		Issue     string `json:"issue"`
		CoverHash string `json:"cover_hash"`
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

	load(
		"../../.validation-node/artwork-full-candidates.json",
		&fixtures,
	)

	load(
		"../../.validation-node/young-avengers-family-issues.json",
		&refs,
	)

	if len(fixtures) == 0 || len(refs) != 42 {
		t.Fatal("Unexpected fixture count")
	}

	type match struct {
		ID       int
		Issue    string
		Distance int
	}

	type observation struct {
		Page     int    `json:"page"`
		Anchor   bool   `json:"anchor"`
		Accepted bool   `json:"accepted"`
		MetronID int    `json:"metronId"`
		Issue    string `json:"issue"`
		Distance int    `json:"distance"`
		Gap      int    `json:"gap"`
	}

	var observations []observation

	tp, fp, tn, fn := 0, 0, 0, 0

	started := time.Now()

	for index, fixture := range fixtures {
		file, err := os.Open(fixture.File)
		if err != nil {
			t.Fatal(err)
		}

		img, _, err := image.Decode(file)
		file.Close()

		if err != nil {
			t.Fatal(err)
		}

		hashes, err := NativeArtworkHashes(img)
		if err != nil {
			t.Fatal(err)
		}

		var matches []match

		for _, ref := range refs {
			distance := 65

			for _, hash := range hashes {
				d, err := CoverHashDistance(
					hash, ref.CoverHash,
				)

				if err == nil && d < distance {
					distance = d
				}
			}

			if distance <= 64 {
				matches = append(matches, match{
					ID:       ref.ID,
					Issue:    ref.Issue,
					Distance: distance,
				})
			}
		}

		sort.Slice(matches, func(i, j int) bool {
			if matches[i].Distance != matches[j].Distance {
				return matches[i].Distance < matches[j].Distance
			}

			return matches[i].ID < matches[j].ID
		})

		if len(matches) < 2 {
			t.Fatal("Insufficient reference hashes")
		}

		best := matches[0]
		gap := matches[1].Distance - best.Distance

		accepted := best.Distance <= 10 && gap >= 8

		status := "REVIEW"

		switch {
		case fixture.Anchor && accepted:
			tp++
			status = "ANCHOR_MATCH"

		case fixture.Anchor && !accepted:
			fn++
			status = "MISSED"

		case !fixture.Anchor && accepted:
			fp++
			status = "FALSE_POSITIVE"

		default:
			tn++
			status = "REVIEW"
		}

		observations = append(observations, observation{
			Page:     fixture.Page,
			Anchor:   fixture.Anchor,
			Accepted: accepted,
			MetronID: best.ID,
			Issue:    best.Issue,
			Distance: best.Distance,
			Gap:      gap,
		})

		fmt.Printf(
			"[%03d/%03d] Page %04d | %-14s | D=%02d Gap=%02d | %s\n",
			index+1, len(fixtures),
			fixture.Page, status,
			best.Distance, gap, best.Issue,
		)
	}

	elapsed := time.Since(started)

	precision := 0.0
	recall := 0.0

	if tp+fp > 0 {
		precision = 100 * float64(tp) / float64(tp+fp)
	}

	if tp+fn > 0 {
		recall = 100 * float64(tp) / float64(tp+fn)
	}

	fmt.Println("\n========== FULL ARTWORK VALIDATION ==========")

	fmt.Printf("Candidates processed: %d/204\n", len(fixtures))
	fmt.Printf("Cover anchors tested: %d\n", tp+fn)
	fmt.Printf("Non-anchor pages tested: %d\n", tn+fp)
	fmt.Printf("Accepted cover anchors: %d\n", tp)
	fmt.Printf("Missed cover anchors: %d\n", fn)
	fmt.Printf("False positives: %d\n", fp)
	fmt.Printf("Correctly rejected non-anchors: %d\n", tn)
	fmt.Printf("Cover detection precision: %.2f%%\n", precision)
	fmt.Printf("Cover detection recall: %.2f%%\n", recall)
	fmt.Printf("Processing time: %.3fs\n", elapsed.Seconds())
	fmt.Printf("Average per candidate: %.3fms\n",
		float64(elapsed.Microseconds())/1000/float64(len(fixtures)))

	encoded, err := json.MarshalIndent(observations, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		"../../.validation-node/native-artwork-full-results.json",
		encoded, 0600,
	); err != nil {
		t.Fatal(err)
	}

	if len(fixtures) != 204 {
		t.Error("Full candidate coverage not established")
	}

	if tp+fn != 42 {
		t.Error("Incomplete anchor coverage")
	}

	if tp < 34 {
		t.Error("Artwork matching regression")
	}

	if fp != 0 {
		t.Error("Unexpected artwork false positives")
	}
}
