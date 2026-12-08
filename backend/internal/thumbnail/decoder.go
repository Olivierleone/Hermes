package thumbnail

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"log"
	"os"
	"os/exec"
	"time"
)

// decoderTimeout limits the duration of an accelerated decode.
const decoderTimeout = 15 * time.Second

// boundedOutput prevents excessive subprocess output allocation.
type boundedOutput struct {
	buffer bytes.Buffer
	limit  int64
}

// Write appends output only while it remains within the configured limit.
func (b *boundedOutput) Write(p []byte) (int, error) {
	if int64(len(p)) > b.limit-int64(b.buffer.Len()) {
		return 0, fmt.Errorf("decoder output exceeds size limit")
	}

	return b.buffer.Write(p)
}

// decodeCover optionally accelerates full-resolution JPEG decoding.
// Unsupported formats and acceleration failures use the native Go decoder.
func decodeCover(
	data []byte,
	config image.Config,
	format string,
) (image.Image, error) {
	if format == "jpeg" &&
		os.Getenv("HERMES_COVER_DECODER") == "turbo" {

		img, err := decodeTurboJPEG(data, config)

		if err == nil {
			if os.Getenv("HERMES_COVER_DEBUG") == "1" {
				log.Print("Cover decoder: turbo")
			}
			return img, nil
		}

		if os.Getenv("HERMES_COVER_DEBUG") == "1" {
			log.Printf("Cover decoder: native fallback: %v", err)
		}
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

// decodeTurboJPEG uses an accurate full-resolution JPEG decode.
// BMP output allows the existing Go image decoder to read the result.
func decodeTurboJPEG(
	data []byte,
	config image.Config,
) (image.Image, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		decoderTimeout,
	)
	defer cancel()

	// Allow bounded storage for RGB pixels, row padding and headers.
	output := &boundedOutput{
		limit: (int64(config.Width)*4+4)*
			int64(config.Height) + 4096,
	}

	cmd := exec.CommandContext(
		ctx,
		"djpeg",
		"-dct", "int",
		"-rgb",
		"-bmp",
		"-strict",
	)

	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout = output

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	// Verify decoded dimensions before allocating the output image.
	decoded, _, err := image.DecodeConfig(
		bytes.NewReader(output.buffer.Bytes()),
	)

	if err != nil {
		return nil, err
	}

	if decoded.Width != config.Width ||
		decoded.Height != config.Height {
		return nil, fmt.Errorf("decoder dimensions mismatch")
	}

	img, _, err := image.Decode(
		bytes.NewReader(output.buffer.Bytes()),
	)

	return img, err
}
