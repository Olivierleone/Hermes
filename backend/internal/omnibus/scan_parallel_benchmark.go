package omnibus

import (
	"bytes"
	"context"
	"hermes/internal/archive"
	"image"
	"io"
	"sync"
)

type parallelPageResult struct {
	feature Features
	skipped bool
	err     error
}

func ScanParallelBenchmark(
	ctx context.Context,
	book archive.Book,
	workers int,
	progress func(int, int),
) (ScanResult, error) {
	result := ScanResult{
		Version:  DetectorVersion,
		NextPage: 1,
	}

	total := book.PageCount()

	if total < 1 || total > MaxPages {
		return result, ErrLimit
	}

	if workers < 1 || workers > 8 {
		return result, ErrLimit
	}

	// Only enable parallel access for CBZ during validation.
	if !archive.IsCBZ(book) {
		return result, ErrLimit
	}

	previous := 0.0

	for start := 1; start <= total; start += workers {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		count := min(workers, total-start+1)
		batch := make([]parallelPageResult, count)

		var wg sync.WaitGroup

		for i := 0; i < count; i++ {
			wg.Add(1)

			go func(i, page int) {
				defer wg.Done()

				batch[i] = extractParallelPage(
					ctx, book, page,
				)
			}(i, start+i)
		}

		wg.Wait()

		for i, item := range batch {
			page := start + i

			if item.err != nil {
				return result, item.err
			}

			if item.skipped {
				result.Skipped = append(result.Skipped, page)
				previous = 0
			} else {
				f := item.feature

				f.Score = (1-f.EdgeWhite)*45 +
					f.Saturation*30 +
					previous*25

				result.Features = append(result.Features, f)
				previous = f.White
			}

			result.NextPage = page + 1

			if progress != nil {
				progress(page, total)
			}
		}
	}

	result.Complete = true

	return result, nil
}

func extractParallelPage(
	ctx context.Context,
	book archive.Book,
	page int,
) parallelPageResult {
	if err := ctx.Err(); err != nil {
		return parallelPageResult{err: err}
	}

	stream, err := book.OpenPage(page - 1)

	if err != nil {
		return parallelPageResult{err: err}
	}

	data, readErr := io.ReadAll(
		io.LimitReader(stream, MaxImageBytes+1),
	)

	closeErr := stream.Close()

	if readErr != nil {
		return parallelPageResult{err: readErr}
	}

	if closeErr != nil {
		return parallelPageResult{err: closeErr}
	}

	if len(data) > MaxImageBytes {
		return parallelPageResult{skipped: true}
	}

	config, _, err := image.DecodeConfig(
		bytes.NewReader(data),
	)

	if err != nil ||
		config.Width < 1 ||
		config.Height < 1 ||
		int64(config.Width)*int64(config.Height) > MaxImagePixels {
		return parallelPageResult{skipped: true}
	}

	if err := ctx.Err(); err != nil {
		return parallelPageResult{err: err}
	}

	decoded, _, err := image.Decode(
		bytes.NewReader(data),
	)

	if err != nil {
		return parallelPageResult{skipped: true}
	}

	return parallelPageResult{
		feature: Extract(decoded, page, 0),
	}
}
