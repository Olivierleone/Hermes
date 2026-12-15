package omnibus

import (
	"image"
	"math"

	"github.com/disintegration/imaging"
)

const NativeArtworkHashVersion = "native-adaptive-phash-v1"

type artworkCrop struct {
	Side   int
	Top    int
	Bottom int
}

func nativeArtworkCrops(img image.Image) []artworkCrop {
	crops := []artworkCrop{
		{0, 0, 0},
		{8, 6, 8},
		{6, 4, 6},
		{6, 6, 6},
		{8, 4, 6},
	}

	b := img.Bounds()
	red := 0

	for _, x := range []float64{.02, .04, .96, .98} {
		for _, y := range []float64{.02, .04, .96, .98} {
			r, g, blue, _ := sampleRGBA(
				img,
				b.Min.X+int(float64(b.Dx())*x),
				b.Min.Y+int(float64(b.Dy())*y),
			)

			rr := float64(r >> 8)
			gg := float64(g >> 8)
			bb := float64(blue >> 8)

			if rr > 1.4*gg &&
				rr > 1.4*bb &&
				rr > 55 {
				red++
			}
		}
	}

	if red >= 10 {
		crops = append(crops,
			artworkCrop{6, 4, 4},
			artworkCrop{6, 4, 8},
			artworkCrop{8, 10, 4},
			artworkCrop{10, 11, 4},
			artworkCrop{8, 12, 6},
			artworkCrop{10, 12, 6},
			artworkCrop{10, 12, 4},
			artworkCrop{8, 14, 4},
		)
	}

	return crops
}

// NativeArtworkHashes generates bounded experimental pHashes
// for multiple cover layouts without contacting Metron.
func NativeArtworkHashes(img image.Image) ([]string, error) {
	if img == nil {
		return nil, ErrInvalidCoverHash
	}

	b := img.Bounds()

	if b.Empty() ||
		int64(b.Dx())*int64(b.Dy()) > MaxImagePixels {
		return nil, ErrLimit
	}

	crops := nativeArtworkCrops(img)
	hashes := make([]string, 0, len(crops))

	round := func(value float64) int {
		return int(math.RoundToEven(value))
	}

	for _, crop := range crops {
		region := image.Rect(
			b.Min.X+round(float64(b.Dx())*float64(crop.Side)/100),
			b.Min.Y+round(float64(b.Dy())*float64(crop.Top)/100),
			b.Min.X+round(float64(b.Dx())*(1-float64(crop.Side)/100)),
			b.Min.Y+round(float64(b.Dy())*(1-float64(crop.Bottom)/100)),
		)

		if region.Empty() {
			continue
		}

		var cropped image.Image = img

		if region != b {
			cropped = imaging.Crop(img, region)
		}

		hash, err := NativePerceptualHash(cropped)
		if err != nil {
			return nil, err
		}

		hashes = append(hashes, hash)
	}

	return hashes, nil
}
