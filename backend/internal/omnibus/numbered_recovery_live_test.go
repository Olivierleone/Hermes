package omnibus

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/archive"
)

func TestNumberedRecoveryLive(t *testing.T) {
	if os.Getenv("HERMES_LIVE_OCR_TEST") != "1" {
		t.Skip("Live OCR test disabled")
	}

	files, err := filepath.Glob(
		"../../../.validation-node/holdout-ultimate-spiderman/*.cbz",
	)

	if err != nil || len(files) != 1 {
		t.Fatal("Expected one validation archive", err)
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

	anchors := []NumberedAnchor{
		{8, 177, .99},
		{10, 219, .99},
		{14, 304, .99},
		{16, 348, .99},
		{27, 585, .99},
		{29, 623, .99},
	}

	expected := map[int]int{
		11: 241,
		12: 262,
		13: 282,
		9:  198,
		15: 326,
		28: 603,
	}

	gaps := PlanNumberedGaps(anchors)

	started := time.Now()
	recovered := 0
	checked := 0

	for _, gap := range gaps {
		fmt.Printf(
			"\nSearching issue #%d | Predicted page: %d\n",
			gap.Issue, gap.PredictedPage,
		)

		searchStart := time.Now()

		result, err := RecoverNumberedGap(
			context.Background(),
			book,
			provider,
			gap,
			nil,
			8,
		)

		if err != nil {
			t.Fatal(err)
		}

		checked += result.Checked

		fmt.Printf(
			"Issue #%d | Page: %d | Confidence: %.3f | Checked: %d | %.3fs | Status: %s\n",
			result.Issue,
			result.Page,
			result.Confidence,
			result.Checked,
			time.Since(searchStart).Seconds(),
			result.Status,
		)

		if result.Page != expected[gap.Issue] ||
			result.Status != "review_required" {
			t.Errorf("Recovery mismatch for issue #%d", gap.Issue)
		} else {
			recovered++
		}
	}

	fmt.Printf("\n========== SUMMARY ==========\n")
	fmt.Printf("Recovered: %d/%d\n", recovered, len(expected))
	fmt.Printf("Physical pages checked: %d/%d\n", checked, book.PageCount())
	fmt.Printf("Total time: %.3fs\n", time.Since(started).Seconds())

	if recovered != len(expected) {
		t.Fatal("Incomplete recovery")
	}
}
