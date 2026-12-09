package thumbnail

import (
	"fmt"
	"image"
	"math"
)

// CropRectangle represents a normalized selection relative
// to the original source artwork.
type CropRectangle struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Validate rejects invalid, nonfinite or out-of-bounds
// crop selections before image processing begins.
func (c CropRectangle) Validate() error {
	values := []float64{
		c.X, c.Y, c.Width, c.Height,
	}

	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("invalid crop coordinates")
		}
	}

	if c.X < 0 || c.Y < 0 ||
		c.Width <= 0 || c.Height <= 0 ||
		c.X+c.Width > 1.000000001 ||
		c.Y+c.Height > 1.000000001 {
		return fmt.Errorf("crop exceeds artwork bounds")
	}

	return nil
}

// PixelBounds converts normalized coordinates into a
// nonempty pixel rectangle within the source image.
func (c CropRectangle) PixelBounds(
	source image.Rectangle,
) (image.Rectangle, error) {
	if err := c.Validate(); err != nil {
		return image.Rectangle{}, err
	}

	width := float64(source.Dx())
	height := float64(source.Dy())

	bounds := image.Rect(
		source.Min.X+int(math.Floor(c.X*width)),
		source.Min.Y+int(math.Floor(c.Y*height)),
		source.Min.X+int(math.Ceil((c.X+c.Width)*width)),
		source.Min.Y+int(math.Ceil((c.Y+c.Height)*height)),
	).Intersect(source)

	if bounds.Empty() {
		return image.Rectangle{}, fmt.Errorf("empty crop selection")
	}

	return bounds, nil
}
