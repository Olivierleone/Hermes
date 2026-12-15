package omnibus

import (
	"fmt"
	"image"
	"math"
	"sort"

	"github.com/disintegration/imaging"
)

const NativePHashVersion = "native-phash-experimental-v1"

var pHashCosines = buildPHashCosines()

func buildPHashCosines() [8][32]float64 {
	var table [8][32]float64

	for frequency := 0; frequency < 8; frequency++ {
		for position := 0; position < 32; position++ {
			table[frequency][position] = math.Cos(
				math.Pi *
					float64(2*position+1) *
					float64(frequency) / 64,
			)
		}
	}

	return table
}

// NativePerceptualHash generates an experimental ImageHash-style
// descriptor. Compatibility must be validated before provider use.
func NativePerceptualHash(img image.Image) (string, error) {
	if img == nil {
		return "", ErrInvalidCoverHash
	}

	bounds := img.Bounds()

	if bounds.Empty() ||
		int64(bounds.Dx())*int64(bounds.Dy()) > MaxImagePixels {
		return "", ErrLimit
	}

	gray := image.NewGray(image.Rect(
		0, 0, bounds.Dx(), bounds.Dy(),
	))

	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			r, g, b, _ := sampleRGBA(
				img, bounds.Min.X+x, bounds.Min.Y+y,
			)

			value := (19595*uint64(r>>8) +
				38470*uint64(g>>8) +
				7471*uint64(b>>8) +
				32768) >> 16

			gray.Pix[y*gray.Stride+x] = uint8(value)
		}
	}

	resized := imaging.Resize(
		gray, 32, 32, imaging.Lanczos,
	)

	var horizontal [32][8]float64

	for y := 0; y < 32; y++ {
		for u := 0; u < 8; u++ {
			sum := 0.0

			for x := 0; x < 32; x++ {
				value := resized.Pix[y*resized.Stride+x*4]

				sum += float64(value) *
					pHashCosines[u][x]
			}

			horizontal[y][u] = sum
		}
	}

	var coefficients [64]float64

	for v := 0; v < 8; v++ {
		for u := 0; u < 8; u++ {
			sum := 0.0

			for y := 0; y < 32; y++ {
				sum += horizontal[y][u] *
					pHashCosines[v][y]
			}

			coefficients[v*8+u] = sum * 4
		}
	}

	ordered := coefficients
	sort.Float64s(ordered[:])

	median := (ordered[31] + ordered[32]) / 2

	var hash uint64

	for _, value := range coefficients {
		hash <<= 1

		if value > median {
			hash |= 1
		}
	}

	return fmt.Sprintf("%016x", hash), nil
}
