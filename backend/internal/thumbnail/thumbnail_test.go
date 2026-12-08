package thumbnail

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestGenerateCoverDimensions verifies aspect ratio preservation
// and prevents smaller source images from being enlarged.
func TestGenerateCoverDimensions(t *testing.T) {
	tests := []struct {
		name                  string
		width, height         int
		wantWidth, wantHeight int
	}{
		{"LargeCover", 1200, 1800, 600, 900},
		{"SmallCover", 300, 450, 300, 450},
		{"LandscapeCover", 1200, 600, 600, 300},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HERMES_COVER_DECODER", "native")

			source := image.NewRGBA(
				image.Rect(0, 0, tt.width, tt.height),
			)

			var data bytes.Buffer

			if err := jpeg.Encode(&data, source, nil); err != nil {
				t.Fatal(err)
			}

			destination := filepath.Join(t.TempDir(), "cover.jpg")

			if err := Generate(&data, destination); err != nil {
				t.Fatal(err)
			}

			file, err := os.Open(destination)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()

			config, err := jpeg.DecodeConfig(file)
			if err != nil {
				t.Fatal(err)
			}

			if config.Width != tt.wantWidth ||
				config.Height != tt.wantHeight {
				t.Fatalf(
					"got %dx%d; want %dx%d",
					config.Width, config.Height,
					tt.wantWidth, tt.wantHeight,
				)
			}
		})
	}
}

// TestGenerateTransparentCover verifies that transparent artwork
// is composited onto a white background before JPEG encoding.
func TestGenerateTransparentCover(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 100, 150))
	var data bytes.Buffer

	if err := png.Encode(&data, source); err != nil {
		t.Fatal(err)
	}

	destination := filepath.Join(t.TempDir(), "cover.jpg")

	if err := Generate(&data, destination); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(destination)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	result, err := jpeg.Decode(file)
	if err != nil {
		t.Fatal(err)
	}

	pixel := color.NRGBAModel.Convert(
		result.At(50, 75),
	).(color.NRGBA)

	if pixel.R < 250 || pixel.G < 250 || pixel.B < 250 {
		t.Fatalf("expected white background; got %v", pixel)
	}
}

// TestGenerateInvalidCover verifies that invalid image data
// does not create an unusable cached cover.
func TestGenerateInvalidCover(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "cover.jpg")

	err := Generate(
		bytes.NewReader([]byte("invalid image")),
		destination,
	)

	if err == nil {
		t.Fatal("expected invalid image error")
	}

	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatal("invalid image must not create a cached cover")
	}
}

// TestCoverQualitySettings protects the original production
// cover resolution and JPEG encoding quality.
func TestCoverQualitySettings(t *testing.T) {
	if DefaultWidth != 600 {
		t.Fatal("cover width must remain 600 pixels")
	}

	if JPEGQuality != 95 {
		t.Fatal("JPEG quality must remain 95")
	}
}
