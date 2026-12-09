package thumbnail

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

// artworkKeyPattern validates content-derived artwork identifiers.
var artworkKeyPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ArtworkDirectory returns persistent storage for manual covers.
// This directory is independent of generated cover cache cleanup.
func ArtworkDirectory() string {
	if directory := os.Getenv("HERMES_ARTWORK_DIR"); directory != "" {
		return directory
	}

	return filepath.Join(
		filepath.Dir(CacheDirectory()),
		"artwork",
	)
}

// CustomArtworkPath returns the stored JPEG path for a
// validated content-derived artwork key.
func CustomArtworkPath(key string) (string, error) {
	if !artworkKeyPattern.MatchString(key) {
		return "", fmt.Errorf("invalid artwork key")
	}

	return filepath.Join(
		ArtworkDirectory(),
		"covers",
		key+".jpg",
	), nil
}

// StoreCustomArtwork generates a manually customized cover,
// derives its identity from the resulting JPEG and publishes
// it without modifying any automatically generated covers.
func StoreCustomArtwork(
	source io.Reader,
	crop CropRectangle,
) (string, error) {
	if err := crop.Validate(); err != nil {
		return "", err
	}

	directory := filepath.Join(
		ArtworkDirectory(), "covers",
	)

	if err := os.MkdirAll(directory, 0755); err != nil {
		return "", err
	}

	stage, err := os.MkdirTemp(directory, ".artwork-stage-")
	if err != nil {
		return "", err
	}

	defer os.RemoveAll(stage)

	stagedCover := filepath.Join(stage, "cover.jpg")

	if err := GenerateCropped(source, stagedCover, crop); err != nil {
		return "", err
	}

	file, err := os.Open(stagedCover)
	if err != nil {
		return "", err
	}

	hash := sha256.New()
	_, readErr := io.Copy(hash, file)
	closeErr := file.Close()

	if readErr != nil {
		return "", readErr
	}

	if closeErr != nil {
		return "", closeErr
	}

	key := hex.EncodeToString(hash.Sum(nil))

	destination, err := CustomArtworkPath(key)
	if err != nil {
		return "", err
	}

	release := CoverLocks.Acquire(destination)
	defer release()

	// Identical generated artwork shares the same stored file.
	if CoverExists(destination) {
		return key, nil
	}

	if err := os.Rename(stagedCover, destination); err != nil {
		return "", err
	}

	return key, nil
}
