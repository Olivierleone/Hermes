package omnibus

import (
	"image"
)

// numberedCornerRegions identifies potential numbered
// chapter tabs. These are recognition hints, not issue identities.
func numberedCornerRegions(img image.Image) []image.Rectangle {
	bounds := img.Bounds()

	if bounds.Dx() < 10 || bounds.Dy() < 10 {
		return nil
	}

	regions := []image.Rectangle{
		image.Rect(
			bounds.Min.X,
			bounds.Min.Y,
			bounds.Min.X+bounds.Dx()*40/100,
			bounds.Min.Y+bounds.Dy()*15/100,
		),
		image.Rect(
			bounds.Min.X+bounds.Dx()*60/100,
			bounds.Min.Y,
			bounds.Max.X,
			bounds.Min.Y+bounds.Dy()*15/100,
		),
	}

	var selected []image.Rectangle

	for _, region := range regions {
		if redTabCoverage(img, region) >= 0.025 {
			selected = append(selected, region)
		}
	}

	return selected
}

func redTabCoverage(img image.Image, region image.Rectangle) float64 {
	region = region.Intersect(img.Bounds())

	if region.Empty() {
		return 0
	}

	red := 0
	total := 0

	// Bound sampling cost independently of source resolution.
	width := min(160, region.Dx())
	height := min(60, region.Dy())

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := sampleRGBA(
				img,
				region.Min.X+x*region.Dx()/width,
				region.Min.Y+y*region.Dy()/height,
			)

			rr, gg, bb := int(r>>8), int(g>>8), int(b>>8)

			if rr > 85 && rr*2 > gg*3 && rr*10 > bb*13 {
				red++
			}

			total++
		}
	}

	return float64(red) / float64(total)
}
