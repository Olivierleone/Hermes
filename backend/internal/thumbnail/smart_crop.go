package thumbnail

import "fmt"

// CropMode identifies a dimension-aware artwork preset.
type CropMode string

const (
	CropOriginal CropMode = "original"
	CropSmart    CropMode = "smart"
	CropLeft     CropMode = "left"
	CropRight    CropMode = "right"
	CropCenter   CropMode = "center"
)

// CoverAspectRatio preserves the existing portrait card proportions.
const CoverAspectRatio = 2.0 / 3.0

// SuggestCrop calculates a normalized crop rectangle
// without decoding or modifying the source image.
//
// Smart mode preserves portrait artwork and prefers the
// right side of wide artwork as a provisional front cover.
func SuggestCrop(
	width, height int,
	mode CropMode,
) (CropRectangle, error) {
	if width <= 0 || height <= 0 {
		return CropRectangle{}, fmt.Errorf("invalid artwork dimensions")
	}

	full := CropRectangle{
		X: 0, Y: 0,
		Width: 1, Height: 1,
	}

	ratio := float64(width) / float64(height)

	switch mode {
	case CropOriginal:
		return full, nil

	case CropSmart:
		if ratio < 0.85 {
			return full, nil
		}

		if ratio >= 1.15 {
			mode = CropRight
		} else {
			mode = CropCenter
		}

	case CropLeft, CropRight, CropCenter:
	// Explicit user-selected alignment.

	default:
		return CropRectangle{}, fmt.Errorf("unknown crop mode")
	}

	crop := full

	if ratio > CoverAspectRatio {
		crop.Width = CoverAspectRatio / ratio

		switch mode {
		case CropLeft:
			crop.X = 0

		case CropRight:
			crop.X = 1 - crop.Width

		default:
			crop.X = (1 - crop.Width) / 2
		}
	} else {
		crop.Height = ratio / CoverAspectRatio
		crop.Y = (1 - crop.Height) / 2
	}

	return crop, crop.Validate()
}
