package thumbnail

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
)

// UploadedArtworkPath returns the persistent path of an
// original uploaded image using its content-derived key.
func UploadedArtworkPath(key string) (string, error) {
	if !artworkKeyPattern.MatchString(key) {
		return "", fmt.Errorf("invalid uploaded artwork key")
	}

	return filepath.Join(
		ArtworkDirectory(),
		"originals",
		key+".image",
	), nil
}

// StoreUploadedArtwork validates and preserves the original
// uploaded image without resizing or recompressing it.
func StoreUploadedArtwork(
	reader io.Reader,
) (string, ArtworkSource, error) {
	source, err := ReadArtworkSource(reader)

	if err != nil {
		return "", ArtworkSource{}, err
	}

	switch source.Format {
	case "jpeg", "png", "webp", "bmp", "gif":
	default:
		return "", ArtworkSource{}, fmt.Errorf("unsupported artwork format")
	}

	// Verify the full image is decodable before storing it.
	workers <- struct{}{}

	err = func() error {
		defer func() { <-workers }()

		config, format, err := image.DecodeConfig(bytes.NewReader(source.Data))
		if err != nil {
			return err
		}

		_, err = decodeCover(source.Data, config, format)
		return err
	}()

	if err != nil {
		return "", ArtworkSource{}, err
	}

	hash := sha256.Sum256(source.Data)
	key := hex.EncodeToString(hash[:])

	destination, err := UploadedArtworkPath(key)
	if err != nil {
		return "", ArtworkSource{}, err
	}

	release := CoverLocks.Acquire(destination)
	defer release()

	if CoverExists(destination) {
		return key, source, nil
	}

	directory := filepath.Dir(destination)

	if err := os.MkdirAll(directory, 0755); err != nil {
		return "", ArtworkSource{}, err
	}

	file, err := os.CreateTemp(directory, ".upload-*")
	if err != nil {
		return "", ArtworkSource{}, err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := io.Copy(
		file, bytes.NewReader(source.Data),
	); err != nil {
		return "", ArtworkSource{}, err
	}

	if err := file.Close(); err != nil {
		return "", ArtworkSource{}, err
	}

	if err := os.Rename(file.Name(), destination); err != nil {
		return "", ArtworkSource{}, err
	}

	return key, source, nil
}

// LoadUploadedArtwork retrieves the preserved original
// image for subsequent manual crop adjustments.
func LoadUploadedArtwork(
	key string,
) (ArtworkSource, error) {
	path, err := UploadedArtworkPath(key)
	if err != nil {
		return ArtworkSource{}, err
	}

	file, err := os.Open(path)
	if err != nil {
		return ArtworkSource{}, err
	}

	defer file.Close()

	source, err := ReadArtworkSource(file)
	if err != nil {
		return ArtworkSource{}, err
	}

	hash := sha256.Sum256(source.Data)

	if hex.EncodeToString(hash[:]) != key {
		return ArtworkSource{}, fmt.Errorf("uploaded artwork integrity mismatch")
	}

	return source, nil
}
