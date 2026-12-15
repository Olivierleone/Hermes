package omnibus

import (
	"bytes"
	"image"

	"github.com/disintegration/imaging"
)

// prepareNumberedOCRPayloads produces bounded OCR inputs
// for potential numbered chapter tabs.
func prepareNumberedOCRPayloads(data []byte) ([][]byte, error) {
	if len(data) == 0 || len(data) > MaxImageBytes {
		return nil, ErrOCRPayload
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))

	if err != nil ||
		config.Width < 1 ||
		config.Height < 1 ||
		int64(config.Width)*int64(config.Height) > MaxImagePixels {
		return nil, ErrOCRPayload
	}

	decoded, _, err := image.Decode(bytes.NewReader(data))

	if err != nil {
		return nil, err
	}

	regions := numberedCornerRegions(decoded)
	outputs := make([][]byte, 0, len(regions))

	for _, region := range regions {
		cropped := imaging.Crop(decoded, region)

		// Match the validated thumbnail-based recognition
		// strategy while keeping intermediate images bounded.
		width := min(288, cropped.Bounds().Dx())

		if cropped.Bounds().Dx() > width {
			cropped = imaging.Resize(
				cropped, width, 0, imaging.Lanczos,
			)
		}

		resized := imaging.Fit(
			imaging.Resize(
				cropped,
				cropped.Bounds().Dx()*4,
				cropped.Bounds().Dy()*4,
				imaging.Lanczos,
			),
			DefaultOCRDimension,
			DefaultOCRDimension,
			imaging.Lanczos,
		)

		var output bytes.Buffer

		if err := imaging.Encode(
			&output,
			resized,
			imaging.JPEG,
			imaging.JPEGQuality(95),
		); err != nil {
			return nil, err
		}

		if output.Len() > MaxOCRPayload {
			return nil, ErrOCRPayload
		}

		outputs = append(outputs, output.Bytes())
	}

	return outputs, nil
}

func prepareNumberedFallbackPayloads(data []byte) ([][]byte, error) {
	if len(data) == 0 || len(data) > MaxImageBytes {
		return nil, ErrOCRPayload
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))

	if err != nil ||
		config.Width < 1 ||
		config.Height < 1 ||
		int64(config.Width)*int64(config.Height) > MaxImagePixels {
		return nil, ErrOCRPayload
	}

	decoded, _, err := image.Decode(bytes.NewReader(data))

	if err != nil {
		return nil, err
	}

	regions := numberedCornerRegions(decoded)

	if len(regions) == 0 {
		return nil, nil
	}

	return encodeOCRRegions(decoded, regions)
}
