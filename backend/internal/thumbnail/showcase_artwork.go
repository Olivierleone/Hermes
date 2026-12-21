package thumbnail

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"

	"github.com/disintegration/imaging"
)

const (
	ShowcaseMaxWidth  = 1600
	ShowcaseMaxHeight = 2400
)

// ShowcaseArtworkPath resolves a validated content-derived
// surface image independently of the library cover cache.
func ShowcaseArtworkPath(key string) (string, error) {
	if !artworkKeyPattern.MatchString(key) {
		return "", fmt.Errorf("invalid showcase artwork key")
	}

	return filepath.Join(
		ArtworkDirectory(),
		"showcase",
		key+".jpg",
	), nil
}

// StoreShowcaseArtwork preserves the selected region's
// aspect ratio, including narrow spine artwork.
func StoreShowcaseArtwork(
	reader io.Reader,
	crop CropRectangle,
) (string, error) {
	if err := crop.Validate(); err != nil {
		return "", err
	}

	workers <- struct{}{}
	defer func() { <-workers }()

	data, err := io.ReadAll(
		io.LimitReader(reader, MaxSourceBytes+1),
	)
	if err != nil {
		return "", err
	}

	if len(data) > MaxSourceBytes {
		return "", fmt.Errorf("showcase source exceeds limit")
	}

	config, format, err := image.DecodeConfig(
		bytes.NewReader(data),
	)
	if err != nil {
		return "", err
	}

	if config.Width <= 0 ||
		config.Height <= 0 ||
		int64(config.Width)*int64(config.Height) > MaxPixels {
		return "", fmt.Errorf("invalid showcase dimensions")
	}

	decoded, err := decodeCover(data, config, format)
	if err != nil {
		return "", err
	}

	bounds, err := crop.PixelBounds(decoded.Bounds())
	if err != nil {
		return "", err
	}

	selected := imaging.Crop(decoded, bounds)

	if selected.Bounds().Dx() > ShowcaseMaxWidth ||
		selected.Bounds().Dy() > ShowcaseMaxHeight {
		selected = imaging.Fit(
			selected,
			ShowcaseMaxWidth,
			ShowcaseMaxHeight,
			imaging.Lanczos,
		)
	}

	if !selected.Opaque() {
		background := imaging.New(
			selected.Bounds().Dx(),
			selected.Bounds().Dy(),
			color.White,
		)

		selected = imaging.Overlay(
			background,
			selected,
			image.Pt(0, 0),
			1.0,
		)
	}

	var encoded bytes.Buffer

	if err := jpeg.Encode(
		&encoded,
		selected,
		&jpeg.Options{Quality: JPEGQuality},
	); err != nil {
		return "", err
	}

	digest := sha256.Sum256(encoded.Bytes())
	key := hex.EncodeToString(digest[:])

	destination, err := ShowcaseArtworkPath(key)
	if err != nil {
		return "", err
	}

	release := CoverLocks.Acquire(destination)
	defer release()

	if CoverExists(destination) {
		return key, nil
	}

	directory := filepath.Dir(destination)

	if err := os.MkdirAll(directory, 0755); err != nil {
		return "", err
	}

	file, err := os.CreateTemp(
		directory,
		".showcase-*.tmp",
	)
	if err != nil {
		return "", err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := file.Write(encoded.Bytes()); err != nil {
		return "", err
	}

	if err := file.Close(); err != nil {
		return "", err
	}

	if err := os.Rename(
		file.Name(),
		destination,
	); err != nil {
		return "", err
	}

	return key, nil
}
