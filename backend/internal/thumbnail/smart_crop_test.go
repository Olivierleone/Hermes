package thumbnail

import (
	"math"
	"testing"
)

// TestSmartCrop verifies portrait preservation, landscape
// cropping and predictable manual alignment presets.
func TestSmartCrop(t *testing.T) {
	cases := []struct {
		name      string
		width     int
		height    int
		mode      CropMode
		x         float64
		cropWidth float64
	}{
		{"Portrait", 600, 900, CropSmart, 0, 1},
		{"DoubleCover", 1200, 900, CropSmart, 0.5, 0.5},
		{"LeftCover", 1200, 900, CropLeft, 0, 0.5},
		{"RightCover", 1200, 900, CropRight, 0.5, 0.5},
		{"CenterCover", 1200, 900, CropCenter, 0.25, 0.5},
		{"SquareCover", 900, 900, CropSmart, 1.0 / 6, 2.0 / 3},
		{"Original", 1200, 900, CropOriginal, 0, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			crop, err := SuggestCrop(
				tc.width, tc.height, tc.mode,
			)

			if err != nil {
				t.Fatal(err)
			}

			if math.Abs(crop.X-tc.x) > 0.000001 ||
				math.Abs(crop.Width-tc.cropWidth) > 0.000001 {
				t.Fatalf("unexpected crop: %+v", crop)
			}

			if err := crop.Validate(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestInvalidSmartCrop rejects invalid dimensions and modes.
func TestInvalidSmartCrop(t *testing.T) {
	if _, err := SuggestCrop(0, 900, CropSmart); err == nil {
		t.Fatal("accepted invalid dimensions")
	}

	if _, err := SuggestCrop(600, 900, "invalid"); err == nil {
		t.Fatal("accepted invalid mode")
	}
}
