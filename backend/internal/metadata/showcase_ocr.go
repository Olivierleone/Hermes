package metadata

import (
	"bytes"
	"context"
	"image"
	"io"
	"strings"

	"github.com/disintegration/imaging"

	"hermes/internal/archive"
	"hermes/internal/omnibus"
)

const (
	showcaseOCRMaxBytes  = 64 << 20
	showcaseOCRMaxPixels = 40_000_000
	showcaseOCRDimension = 1100
)

func DetectShowcaseOCRBack(
	ctx context.Context,
	book archive.Book,
	provider omnibus.OCRProvider,
) (*ShowcaseCandidate, error) {
	if provider == nil || book.PageCount() < 2 {
		return nil, nil
	}

	// Avoid expensive sequential extraction from solid RAR archives.
	if solid, ok := book.(interface{ IsSolid() bool }); ok && solid.IsSolid() {
		return nil, nil
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	page := book.PageCount()

	stream, err := book.OpenPage(page - 1)
	if err != nil {
		return nil, err
	}

	data, readErr := io.ReadAll(
		io.LimitReader(stream, showcaseOCRMaxBytes+1),
	)
	closeErr := stream.Close()

	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if len(data) == 0 || len(data) > showcaseOCRMaxBytes {
		return nil, nil
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, nil
	}

	if config.Width < 1 || config.Height < 1 ||
		int64(config.Width) > int64(showcaseOCRMaxPixels)/int64(config.Height) {
		return nil, nil
	}

	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil
	}

	resized := imaging.Fit(
		decoded,
		showcaseOCRDimension,
		showcaseOCRDimension,
		imaging.Lanczos,
	)

	var payload bytes.Buffer

	if err := imaging.Encode(
		&payload,
		resized,
		imaging.JPEG,
		imaging.JPEGQuality(85),
	); err != nil {
		return nil, err
	}

	if payload.Len() > omnibus.MaxOCRPayload {
		return nil, nil
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result, err := provider.Recognize(
		ctx,
		omnibus.OCRRequest{
			Page:  page,
			Image: payload.Bytes(),
		},
	)

	if err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Use individual boxes to avoid losing evidence beyond
	// the worker's combined 512-character text limit.
	texts := make([]string, 0, len(result.Boxes))

	for _, box := range result.Boxes {
		if box.Confidence >= 0.70 {
			texts = append(texts, box.Text)
		}
	}

	evidence := EvaluateShowcaseCollectionText(
		strings.Join(texts, " "),
	)

	if !evidence.StrongEvidence {
		return nil, nil
	}

	filename, err := book.PageName(page - 1)
	if err != nil {
		return nil, err
	}

	return &ShowcaseCandidate{
		Surface:        "back",
		SourcePage:     page,
		Filename:       filename,
		Evidence:       "ocr_collection",
		ReviewRequired: true,
	}, nil
}
