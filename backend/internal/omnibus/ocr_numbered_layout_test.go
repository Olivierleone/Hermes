package omnibus

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestNumberedCornerRegions(t *testing.T) {
	for _, side := range []string{"left", "right", "none", "both"} {
		t.Run(side, func(t *testing.T) {
			img := image.NewRGBA(image.Rect(0, 0, 400, 600))

			draw.Draw(
				img, img.Bounds(),
				image.NewUniform(color.White),
				image.Point{}, draw.Src,
			)

			red := image.NewUniform(color.RGBA{
				R: 210, G: 30, B: 30, A: 255,
			})

			if side == "left" || side == "both" {
				draw.Draw(img, image.Rect(0, 0, 40, 50),
					red, image.Point{}, draw.Src)
			}

			if side == "right" || side == "both" {
				draw.Draw(img, image.Rect(360, 0, 400, 50),
					red, image.Point{}, draw.Src)
			}

			regions := numberedCornerRegions(img)

			expected := 1
			if side == "none" {
				expected = 0
			}
			if side == "both" {
				expected = 2
			}

			if len(regions) != expected {
				t.Fatalf("expected %d regions, got %d",
					expected, len(regions))
			}

			if side == "left" && regions[0].Min.X != 0 {
				t.Fatal("incorrect left region")
			}

			if side == "right" && regions[0].Min.X != 240 {
				t.Fatal("incorrect right region")
			}
		})
	}
}
