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

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

// DefaultWidth sets the maximum generated cover width in pixels; smaller images are not enlarged.
const DefaultWidth = 600

// JPEGQuality sets the JPEG encoder quality to 95.
const JPEGQuality = 95

// MaxPixels limits decoded image area to forty million pixels.
const MaxPixels = 40000000

// MaxSourceBytes limits compressed source image data to 64 MiB.
const MaxSourceBytes = 64 * 1024 * 1024

// workers bounds concurrent thumbnail generation to four operations.
var workers = make(chan struct{}, 4)

// Generate reads a bounded image source, checks dimensions before decoding, resizes with Lanczos and composites onto white. Encodes JPEG to a temporary file in the destination directory before renaming it. Returns read, decode, validation or filesystem errors; caller owns source.
func Generate(source io.Reader, destination string) error {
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

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}

	if config.Width <= 0 || config.Height <= 0 ||
		int64(config.Width)*int64(config.Height) > MaxPixels {
		return fmt.Errorf("invalid or oversized cover")
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return err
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

	background := imaging.New(
		resized.Bounds().Dx(),
		resized.Bounds().Dy(),
		color.White,
	)

	result := imaging.Overlay(
		background,
		resized,
		image.Pt(0, 0),
		1.0,
	)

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
