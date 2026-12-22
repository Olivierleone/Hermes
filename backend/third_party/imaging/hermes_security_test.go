package imaging

import (
	"image"
	"image/color"
	"testing"
)

func TestHermesMalformedPalette(t *testing.T) {
	img := image.NewPaletted(
		image.Rect(0, 0, 2, 1),
		color.Palette{color.Black},
	)

	img.Pix[1] = 255

	result := Clone(img)

	if result.Bounds() != img.Bounds() {
		t.Fatal("unexpected image bounds")
	}

	if got := result.NRGBAAt(0, 0); got != (color.NRGBA{A: 255}) {
		t.Fatalf("valid palette entry changed: %v", got)
	}

	if got := result.NRGBAAt(1, 0); got != (color.NRGBA{}) {
		t.Fatalf("invalid palette entry: %v", got)
	}
}
