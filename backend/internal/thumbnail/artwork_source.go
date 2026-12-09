package thumbnail

import (
	"bytes"
	"fmt"
	"image"
	"io"
)

// ArtworkSource contains bounded original artwork
// and its dimensions before cropping or resizing.
type ArtworkSource struct {
	Data   []byte
	Width  int
	Height int
	Format string
}

// ReadArtworkSource validates source size and image dimensions
// without performing a full image decode.
func ReadArtworkSource(reader io.Reader) (ArtworkSource, error) {
	data, err := io.ReadAll(
		io.LimitReader(reader, MaxSourceBytes+1),
	)

	if err != nil {
		return ArtworkSource{}, err
	}

	if len(data) > MaxSourceBytes {
		return ArtworkSource{}, fmt.Errorf("artwork exceeds source size limit")
	}

	config, format, err := image.DecodeConfig(
		bytes.NewReader(data),
	)

	if err != nil {
		return ArtworkSource{}, err
	}

	if config.Width <= 0 ||
		config.Height <= 0 ||
		int64(config.Width)*int64(config.Height) > MaxPixels {
		return ArtworkSource{}, fmt.Errorf("invalid or oversized artwork")
	}

	return ArtworkSource{
		Data:   data,
		Width:  config.Width,
		Height: config.Height,
		Format: format,
	}, nil
}
