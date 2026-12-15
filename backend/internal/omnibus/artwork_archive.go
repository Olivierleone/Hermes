package omnibus

import (
	"bytes"
	"context"
	"image"

	"hermes/internal/archive"

	"github.com/disintegration/imaging"
)

const ArtworkMaxDimension = 1100

func NewArchiveArtworkLoader(
	book archive.Book,
) ArtworkPageLoader {
	return func(
		ctx context.Context,
		page int,
	) (image.Image, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if page < 1 ||
			page > book.PageCount() ||
			page > MaxPages {
			return nil, ErrLimit
		}

		data, err := readOCRPage(ctx, book, page)

		if err != nil {
			return nil, err
		}

		config, _, err := image.DecodeConfig(
			bytes.NewReader(data),
		)

		if err != nil {
			return nil, err
		}

		if config.Width < 1 ||
			config.Height < 1 ||
			int64(config.Width)*int64(config.Height) > MaxImagePixels {
			return nil, ErrLimit
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		decoded, _, err := image.Decode(
			bytes.NewReader(data),
		)

		if err != nil {
			return nil, err
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		bounds := decoded.Bounds()

		if bounds.Dx() > ArtworkMaxDimension ||
			bounds.Dy() > ArtworkMaxDimension {
			decoded = imaging.Fit(
				decoded,
				ArtworkMaxDimension,
				ArtworkMaxDimension,
				imaging.Lanczos,
			)
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		return decoded, nil
	}
}
