package omnibus

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"hermes/internal/archive"
)

func TestAutomaticNumberedRecognitionLive(t *testing.T) {
	if os.Getenv("HERMES_LIVE_OCR_TEST") != "1" {
		t.Skip("Live OCR test disabled")
	}

	root := "../../../.validation-node/holdout-ultimate-spiderman"

	files, err := filepath.Glob(filepath.Join(root, "*.cbz"))
	if err != nil || len(files) != 1 {
		t.Fatal("Validation archive unavailable", err)
	}

	book, err := archive.Open(files[0])
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	provider := NewConfiguredOCR()
	if provider == nil {
		t.Fatal("OCR provider unavailable")
	}

	var scan struct {
		Candidates []Candidate `json:"candidates"`
	}

	data, err := os.ReadFile(filepath.Join(root, "native-scan-v2.json"))
	if err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}), &scan); err != nil {
		t.Fatal(err)
	}

	var catalog []struct {
		ID     int    `json:"id"`
		Number string `json:"number"`
		Series struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"series"`
	}

	data, err = os.ReadFile(
		"../../.validation-node/ultimate-spiderman-issues.json",
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}), &catalog); err != nil {
		t.Fatal(err)
	}

	refs := make([]IssueReference, 0, len(catalog))
	series := make(map[int]bool)
	allowed := make(map[string]bool)

	for _, item := range catalog {
		number := strings.TrimSpace(item.Number)

		if number == "½" || number == "Â½" {
			number = "1/2"
		}

		series[item.Series.ID] = true
		allowed[number] = true

		refs = append(refs, IssueReference{
			ID:     strconv.Itoa(item.ID),
			Series: item.Series.Name,
			Number: number,
		})
	}

	if len(series) != 1 || len(refs) != 40 {
		t.Fatal("Expected 40 references from one series")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Minute,
	)
	defer cancel()

	started := time.Now()

	var anchors []NumberedAnchor
	recognized := make(map[string][]int)

	fmt.Printf("Candidates: %d\n", len(scan.Candidates))
	fmt.Printf("Catalog references: %d\n", len(refs))

	for index, candidate := range scan.Candidates {
		data, err := readOCRPage(ctx, book, candidate.Page)
		if err != nil {
			t.Fatal(err)
		}

		var evidence OCRResult
		matches := make(map[string]bool)

		for _, prepare := range []func([]byte) ([][]byte, error){
			prepareNumberedOCRPayloads,
			prepareNumberedFallbackPayloads,
		} {
			payloads, err := prepare(data)
			if err != nil {
				t.Fatal(err)
			}

			for _, payload := range payloads {
				result, err := provider.Recognize(
					ctx,
					OCRRequest{
						Page:  candidate.Page,
						Image: payload,
					},
				)

				if err != nil {
					t.Fatal(err)
				}

				evidence.Boxes = append(evidence.Boxes, result.Boxes...)

				for _, box := range result.Boxes {
					number := strings.TrimSpace(box.Text)

					if allowed[number] &&
						box.Confidence >= .90 &&
						box.Confidence <= 1 {
						matches[number] = true
					}
				}
			}

			if len(matches) > 0 {
				break
			}
		}

		label := "-"

		if len(matches) == 1 {
			for number := range matches {
				recognized[number] = append(
					recognized[number], candidate.Page,
				)
				label = number
			}

			if anchor, ok := NumberedAnchorFromOCR(
				candidate.Page, evidence, refs,
			); ok {
				anchors = append(anchors, anchor)
			}
		} else if len(matches) > 1 {
			label = "AMBIGUOUS"
		}

		fmt.Printf(
			"[%d/%d] Page %04d | OCR: %s | %.2fs\n",
			index+1,
			len(scan.Candidates),
			candidate.Page,
			label,
			time.Since(started).Seconds(),
		)
	}

	initialElapsed := time.Since(started)

	fmt.Printf("\nInitial unique numbers: %d/%d\n",
		len(recognized), len(refs))

	// Exclude duplicate issue-number anchors from gap planning.
	var uniqueAnchors []NumberedAnchor

	for _, anchor := range anchors {
		if len(recognized[strconv.Itoa(anchor.Issue)]) == 1 {
			uniqueAnchors = append(uniqueAnchors, anchor)
		}
	}

	gaps := PlanNumberedGaps(uniqueAnchors)

	fmt.Printf("Predicted gaps: %d\n", len(gaps))

	var recoveries []NumberedRecovery

	for _, gap := range gaps {
		number := strconv.Itoa(gap.Issue)

		if !allowed[number] || len(recognized[number]) > 0 {
			continue
		}

		fmt.Printf(
			"Searching #%d near page %d\n",
			gap.Issue, gap.PredictedPage,
		)

		result, err := RecoverNumberedGap(
			ctx, book, provider, gap, nil, 8,
		)

		if err != nil {
			t.Fatal(err)
		}

		recoveries = append(recoveries, result)

		if result.Status == "review_required" {
			recognized[number] = append(
				recognized[number], result.Page,
			)
		}

		fmt.Printf(
			"Issue #%d | Page %d | Confidence %.3f | %s\n",
			result.Issue, result.Page,
			result.Confidence, result.Status,
		)
	}

	var missing []string
	var ambiguous []string

	for number := range allowed {
		if len(recognized[number]) == 0 {
			missing = append(missing, number)
		}

		if len(recognized[number]) > 1 {
			ambiguous = append(ambiguous, number)
		}
	}

	sort.Strings(missing)
	sort.Strings(ambiguous)

	report := map[string]any{
		"recognized":     recognized,
		"recoveries":     recoveries,
		"missing":        missing,
		"ambiguous":      ambiguous,
		"initialSeconds": initialElapsed.Seconds(),
		"totalSeconds":   time.Since(started).Seconds(),
		"status":         "review_required",
	}

	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(root, "automatic-recognition.json"),
		encoded, 0600,
	); err != nil {
		t.Fatal(err)
	}

	fmt.Printf("\n========== SUMMARY ==========\n")
	fmt.Printf("Recognized numbers: %d/%d\n",
		len(recognized), len(refs))
	fmt.Printf("Missing: %v\n", missing)
	fmt.Printf("Ambiguous: %v\n", ambiguous)
	fmt.Printf("Initial OCR: %.3fs\n", initialElapsed.Seconds())
	fmt.Printf("Total recognition: %.3fs\n",
		time.Since(started).Seconds())
	fmt.Println("Saved automatic-recognition.json")
}
