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

func TestShowcaseArtworkGeneration(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("HERMES_ARTWORK_DIR", directory)

	full := CropRectangle{
		Width:  1,
		Height: 1,
	}

	makeImage := func(width, height int) []byte {
		t.Helper()

		img := image.NewNRGBA(
			image.Rect(0, 0, width, height),
		)

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				img.SetNRGBA(x, y, color.NRGBA{
					R: 180,
					G: 40,
					B: 60,
					A: 255,
				})
			}
		}

		var output bytes.Buffer

		if err := png.Encode(&output, img); err != nil {
			t.Fatal(err)
		}

		return output.Bytes()
	}

	store := func(data []byte, crop CropRectangle) string {
		t.Helper()

		key, err := StoreShowcaseArtwork(
			bytes.NewReader(data),
			crop,
		)

		if err != nil {
			t.Fatal(err)
		}

		return key
	}

	dimensions := func(key string) (int, int) {
		t.Helper()

		path, err := ShowcaseArtworkPath(key)
		if err != nil {
			t.Fatal(err)
		}

		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()

		config, err := jpeg.DecodeConfig(file)
		if err != nil {
			t.Fatal(err)
		}

		return config.Width, config.Height
	}

	t.Run("front cover proportions", func(t *testing.T) {
		key := store(makeImage(600, 900), full)
		w, h := dimensions(key)

		if w != 600 || h != 900 {
			t.Fatalf("unexpected dimensions %dx%d", w, h)
		}
	})

	t.Run("narrow spine proportions", func(t *testing.T) {
		key := store(makeImage(120, 1800), full)
		w, h := dimensions(key)

		if w != 120 || h != 1800 {
			t.Fatalf("spine distorted: %dx%d", w, h)
		}
	})

	t.Run("tall spine height limit", func(t *testing.T) {
		key := store(makeImage(200, 4000), full)
		w, h := dimensions(key)

		if w != 120 || h != 2400 {
			t.Fatalf("unexpected resized spine %dx%d", w, h)
		}
	})

	t.Run("wide artwork width limit", func(t *testing.T) {
		key := store(makeImage(3200, 1200), full)
		w, h := dimensions(key)

		if w != 1600 || h != 600 {
			t.Fatalf("unexpected resized artwork %dx%d", w, h)
		}
	})

	t.Run("wraparound spine crop", func(t *testing.T) {
		img := image.NewNRGBA(
			image.Rect(0, 0, 1400, 900),
		)

		for y := 0; y < 900; y++ {
			for x := 0; x < 1400; x++ {
				c := color.NRGBA{R: 220, A: 255}

				if x >= 600 && x < 800 {
					c = color.NRGBA{G: 220, A: 255}
				} else if x >= 800 {
					c = color.NRGBA{B: 220, A: 255}
				}

				img.SetNRGBA(x, y, c)
			}
		}

		var output bytes.Buffer

		if err := png.Encode(&output, img); err != nil {
			t.Fatal(err)
		}

		key := store(output.Bytes(), CropRectangle{
			X:      600.0 / 1400.0,
			Width:  200.0 / 1400.0,
			Height: 1,
		})

		w, h := dimensions(key)

		if w < 200 || w > 202 || h != 900 {
			t.Fatalf("incorrect crop dimensions %dx%d", w, h)
		}

		path, err := ShowcaseArtworkPath(key)
		if err != nil {
			t.Fatal(err)
		}

		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()

		decoded, err := jpeg.Decode(file)
		if err != nil {
			t.Fatal(err)
		}

		r, g, b, _ := decoded.At(w/2, h/2).RGBA()

		if g <= r || g <= b {
			t.Fatal("crop selected the wrong artwork region")
		}
	})

	t.Run("no unnecessary upscaling", func(t *testing.T) {
		key := store(makeImage(30, 150), full)
		w, h := dimensions(key)

		if w != 30 || h != 150 {
			t.Fatal("small artwork was enlarged")
		}
	})

	t.Run("content deduplication", func(t *testing.T) {
		data := makeImage(80, 400)

		first := store(data, full)
		second := store(data, full)

		if first != second {
			t.Fatal("identical artwork has different keys")
		}
	})

	t.Run("independent storage", func(t *testing.T) {
		key := store(makeImage(100, 300), full)

		path, err := ShowcaseArtworkPath(key)
		if err != nil {
			t.Fatal(err)
		}

		expected := filepath.Join(
			directory,
			"showcase",
			key+".jpg",
		)

		if path != expected {
			t.Fatal("showcase artwork stored in wrong directory")
		}
	})

	t.Run("invalid image rejected", func(t *testing.T) {
		_, err := StoreShowcaseArtwork(
			bytes.NewReader([]byte("not an image")),
			full,
		)

		if err == nil {
			t.Fatal("invalid image accepted")
		}
	})

	t.Run("invalid crop rejected", func(t *testing.T) {
		_, err := StoreShowcaseArtwork(
			bytes.NewReader(makeImage(100, 200)),
			CropRectangle{Width: 2, Height: 1},
		)

		if err == nil {
			t.Fatal("invalid crop accepted")
		}
	})

	t.Run("invalid storage key rejected", func(t *testing.T) {
		if _, err := ShowcaseArtworkPath("../invalid"); err == nil {
			t.Fatal("invalid storage key accepted")
		}
	})

	t.Run("transparent artwork composited", func(t *testing.T) {
		img := image.NewNRGBA(image.Rect(0, 0, 60, 300))
		var output bytes.Buffer

		if err := png.Encode(&output, img); err != nil {
			t.Fatal(err)
		}

		key := store(output.Bytes(), full)

		path, err := ShowcaseArtworkPath(key)
		if err != nil {
			t.Fatal(err)
		}

		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()

		decoded, err := jpeg.Decode(file)
		if err != nil {
			t.Fatal(err)
		}

		r, g, b, _ := decoded.At(30, 150).RGBA()

		if r < 64000 || g < 64000 || b < 64000 {
			t.Fatal("transparent background was not composited")
		}
	})
}
