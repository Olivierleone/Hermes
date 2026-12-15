package omnibus

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNumberedOCRLive(t *testing.T) {
	if os.Getenv("HERMES_LIVE_OCR_TEST") != "1" {
		t.Skip("Live OCR test disabled")
	}

	provider := NewConfiguredOCR()

	if provider == nil {
		t.Fatal("OCR provider unavailable")
	}

	samples := []struct {
		page     int
		expected string
	}{
		{4, "1"},
		{50, "2"},
		{73, "3"},
		{219, "10"},
		{389, "18"},
		{862, "1/2"},
	}

	root := "../../../.validation-node/holdout-ultimate-spiderman/candidate-pages"

	started := time.Now()
	passed := 0

	for _, sample := range samples {
		filename := filepath.Join(
			root,
			fmt.Sprintf("page-%04d.jpg", sample.page),
		)

		data, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}

		payloads, err := prepareNumberedOCRPayloads(data)
		if err != nil {
			t.Fatal(err)
		}

		pageStart := time.Now()
		matched := false

		for _, payload := range payloads {
			result, err := provider.Recognize(
				context.Background(),
				OCRRequest{
					Page:  sample.page,
					Image: payload,
				},
			)

			if err != nil {
				t.Fatal(err)
			}

			for _, box := range result.Boxes {
				if box.Text == sample.expected &&
					box.Confidence >= .90 {
					matched = true
				}
			}

			fmt.Printf(
				"Page %04d | Expected #%s | OCR: %q | Confidence: %.3f\n",
				sample.page,
				sample.expected,
				result.Text,
				result.Confidence,
			)
		}

		if matched {
			passed++
			fmt.Printf("PASS | %.3fs\n", time.Since(pageStart).Seconds())
		} else {
			t.Errorf("Page %d: expected #%s not recognized",
				sample.page, sample.expected)
		}
	}

	fmt.Printf("\nRecognized: %d/%d\n", passed, len(samples))
	fmt.Printf("Total time: %.3fs\n", time.Since(started).Seconds())
}
