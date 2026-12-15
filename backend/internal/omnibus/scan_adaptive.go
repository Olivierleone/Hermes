package omnibus

import (
	"context"
	"os"
	"runtime"
	"strconv"
	"sync"

	"hermes/internal/archive"
)

// NativeWorkerCount uses conservative defaults.
// Explicit overrides cannot exceed available Go CPU capacity.
func NativeWorkerCount() int {
	cpus := runtime.GOMAXPROCS(0)

	if raw := os.Getenv("HERMES_OMNIBUS_WORKERS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 1 && n <= 8 {
			return min(n, cpus)
		}
	}

	return 1
}

// ScanAdaptive preserves the sequential scanner for unsupported
// archive implementations and low-resource configurations.
func ScanAdaptive(
	ctx context.Context,
	book archive.Book,
	prior ScanResult,
	busy func() bool,
) (ScanResult, error) {
	workers := NativeWorkerCount()

	if !archive.IsCBZ(book) || workers == 1 {
		return Scan(ctx, book, prior, busy)
	}

	return scanParallelResumable(ctx, book, prior, busy, workers)
}

func scanParallelResumable(
	ctx context.Context,
	book archive.Book,
	prior ScanResult,
	busy func() bool,
	workers int,
) (ScanResult, error) {
	result := prior
	total := book.PageCount()

	if result.Version != "" && result.Version != DetectorVersion {
		return result, ErrLimit
	}

	result.Version = DetectorVersion

	if total < 1 || total > MaxPages ||
		len(prior.Features) > MaxPages ||
		len(prior.Skipped) > MaxPages ||
		workers < 1 || workers > 8 {
		return result, ErrLimit
	}

	if result.NextPage < 1 {
		result.NextPage = 1
	}

	if result.NextPage > total+1 {
		return result, ErrLimit
	}

	previous := 0.0

	if len(result.Features) > 0 {
		last := result.Features[len(result.Features)-1]

		if last.Page == result.NextPage-1 {
			previous = last.White
		}
	}

	for start := result.NextPage; start <= total; {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		if busy != nil && busy() {
			return result, ErrDeferred
		}

		count := min(workers, total-start+1)
		batch := make([]parallelPageResult, count)

		var wg sync.WaitGroup

		for i := 0; i < count; i++ {
			wg.Add(1)

			go func(i, page int) {
				defer wg.Done()

				batch[i] = extractParallelPage(ctx, book, page)
			}(i, start+i)
		}

		wg.Wait()

		// Commit completed features strictly in reading order.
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
		}

		start += count
	}

	result.Complete = true
	return result, nil
}
