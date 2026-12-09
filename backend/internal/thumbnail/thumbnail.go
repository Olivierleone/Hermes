// Package thumbnail generates bounded JPEG covers from comic pages.
package thumbnail

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/bmp"

	_ "golang.org/x/image/webp"
)

// DefaultWidth sets the maximum generated cover width in pixels; smaller images are not enlarged.
const DefaultWidth = 600

// JPEGQuality preserves high-fidelity cover encoding at 95.
const JPEGQuality = 95

// MaxPixels limits decoded image area to forty million pixels.
const MaxPixels = 40000000

// MaxSourceBytes limits compressed source image data to 64 MiB.
const MaxSourceBytes = 64 * 1024 * 1024

// DefaultWorkers defines the default cover generation concurrency.
const DefaultWorkers = 4

// MaxWorkers bounds cover generation concurrency to protect system resources.
const MaxWorkers = 8

// resolveWorkerCount validates a configured worker count.
// Invalid or missing values fall back to DefaultWorkers.
func resolveWorkerCount(value string) int {
	count, err := strconv.Atoi(value)

	if err != nil || count < 1 || count > MaxWorkers {
		return DefaultWorkers
	}

	return count
}

// workers limits concurrent thumbnail generation using the configured capacity.
var workers = make(
	chan struct{},
	resolveWorkerCount(os.Getenv("HERMES_COVER_WORKERS")),
)

// Generate reads a bounded image source, checks dimensions before decoding, resizes with Lanczos filtering and composites transparent images onto white. Encodes JPEG to a temporary file in the destination directory before renaming it. Returns read, decode, validation or filesystem errors; caller owns source.
func Generate(source io.Reader, destination string) error {
	return generate(source, destination, nil)
}

// GenerateCropped creates a high-quality cover from a
// normalized selection of the original full-resolution image.
func GenerateCropped(
	source io.Reader,
	destination string,
	crop CropRectangle,
) error {
	if err := crop.Validate(); err != nil {
		return err
	}

	return generate(source, destination, &crop)
}

// generate shares the bounded decoding and encoding pipeline
// between original and manually cropped cover artwork.
func generate(
	source io.Reader,
	destination string,
	crop *CropRectangle,
) error {
	workers <- struct{}{}
	defer func() { <-workers }()

	data, err := io.ReadAll(
		io.LimitReader(source, MaxSourceBytes+1),
	)
	if err != nil {
		return err
	}

	if len(data) > MaxSourceBytes {
		return fmt.Errorf("cover exceeds source size limit")
	}

	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}

	if config.Width <= 0 || config.Height <= 0 ||
		int64(config.Width)*int64(config.Height) > MaxPixels {
		return fmt.Errorf("invalid or oversized cover")
	}

	img, err := decodeCover(data, config, format)
	if err != nil {
		return err
	}

	if crop != nil {
		bounds, err := crop.PixelBounds(img.Bounds())
		if err != nil {
			return err
		}

		img = imaging.Crop(img, bounds)
	}

	width := img.Bounds().Dx()

	if width > DefaultWidth {
		width = DefaultWidth
	}

	resized := imaging.Resize(
		img,
		width,
		0,
		imaging.Lanczos,
	)

	result := resized

	// Opaque covers do not require background compositing.
	// Preserve a white background for transparent source artwork.
	if !resized.Opaque() {
		background := imaging.New(
			resized.Bounds().Dx(),
			resized.Bounds().Dy(),
			color.White,
		)

		result = imaging.Overlay(
			background,
			resized,
			image.Pt(0, 0),
			1.0,
		)
	}

	dir := filepath.Dir(destination)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.CreateTemp(dir, "cover-*.tmp")
	if err != nil {
		return err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	err = jpeg.Encode(file, result, &jpeg.Options{
		Quality: JPEGQuality,
	})

	if err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), destination)
}
