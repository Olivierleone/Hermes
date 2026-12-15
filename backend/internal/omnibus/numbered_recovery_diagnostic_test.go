package omnibus

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/archive"
)

func TestNumberedRecoveryDiagnostic(t *testing.T) {
	if os.Getenv("HERMES_LIVE_OCR_TEST") != "1" {
		t.Skip("Live OCR test disabled")
	}

	files, err := filepath.Glob(
		"../../../.validation-node/holdout-ultimate-spiderman/*.cbz",
	)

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
		t.Fatal("OCR unavailable")
	}

	data, err := readOCRPage(context.Background(), book, 603)
	if err != nil {
		t.Fatal(err)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	b := img.Bounds()

	regions := []image.Rectangle{
		image.Rect(
			b.Min.X, b.Min.Y,
			b.Min.X+b.Dx()*40/100,
			b.Min.Y+b.Dy()*15/100,
		),
		image.Rect(
			b.Min.X+b.Dx()*60/100, b.Min.Y,
			b.Max.X,
			b.Min.Y+b.Dy()*15/100,
		),
	}

	fmt.Printf("Image dimensions: %dx%d\n", b.Dx(), b.Dy())

	for i, region := range regions {
		fmt.Printf(
			"Corner %d | Red coverage: %.4f%%\n",
			i+1, redTabCoverage(img, region)*100,
		)
	}

	filtered, err := prepareNumberedOCRPayloads(data)
	if err != nil {
		t.Fatal(err)
	}

	unfiltered, err := encodeOCRRegions(img, regions)
	if err != nil {
		t.Fatal(err)
	}

	for _, group := range []struct {
		name     string
		payloads [][]byte
	}{
		{"Filtered numbered crops", filtered},
		{"Unfiltered corner crops", unfiltered},
	} {
		fmt.Printf("\n=== %s ===\n", group.name)
		fmt.Printf("Payloads: %d\n", len(group.payloads))

		for i, payload := range group.payloads {
			result, err := provider.Recognize(
				context.Background(),
				OCRRequest{Page: 603, Image: payload},
			)

			if err != nil {
				t.Fatal(err)
			}

			fmt.Printf("Region %d | Text: %q\n", i+1, result.Text)

			for _, box := range result.Boxes {
				fmt.Printf(
					"Text: %q | Confidence: %.6f\n",
					box.Text, box.Confidence,
				)
			}
		}
	}
}
