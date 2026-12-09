package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"hermes/internal/archive"
)

const iterations = 30
const maxPageBytes = 128 * 1024 * 1024

func report(name string, values []float64) {
	sort.Float64s(values)

	total := 0.0

	for _, value := range values {
		total += value
	}

	p95 := (95*len(values)+99)/100 - 1

	fmt.Printf(
		"%-25s mean=%8.3f ms | median=%8.3f ms | p95=%8.3f ms | max=%8.3f ms\n",
		name,
		total/float64(len(values)),
		values[len(values)/2],
		values[p95],
		values[len(values)-1],
	)
}

func elapsed(start time.Time) float64 {
	return float64(time.Since(start).Nanoseconds()) / 1e6
}

func pageHash(book archive.Book, index int) (string, error) {
	stream, err := book.OpenPage(index)

	if err != nil {
		return "", err
	}

	defer stream.Close()

	hash := sha256.New()

	size, err := io.Copy(
		hash,
		io.LimitReader(stream, maxPageBytes+1),
	)

	if err != nil {
		return "", err
	}

	if size > maxPageBytes {
		return "", fmt.Errorf("page exceeds size limit")
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func benchmark(filename, parent string) error {
	info, err := os.Stat(filename)

	if err != nil {
		return err
	}

	fmt.Printf("\n=== %s ===\n", filepath.Base(filename))
	fmt.Printf("Archive size: %.2f MiB\n", float64(info.Size())/1048576)

	// Establish an uncached decoder baseline.
	if err := os.Setenv("HERMES_RAR_INDEX_DIR", ""); err != nil {
		return err
	}

	baseline, err := archive.OpenCBR(filename)

	if err != nil {
		return err
	}

	count := baseline.PageCount()

	positions := []int{0, count / 2, count - 1}
	hashes := make(map[int]string)

	for _, position := range positions {
		hash, err := pageHash(baseline, position)

		if err != nil {
			baseline.Close()
			return err
		}

		hashes[position] = hash
	}

	baseline.Close()

	ordinaryTimes := make([]float64, 0, iterations)
	creationTimes := make([]float64, 0, iterations)
	restoreTimes := make([]float64, 0, iterations)
	pageTimes := make([]float64, 0, iterations)

	verified := 0

	for i := 0; i < iterations; i++ {
		if err := os.Setenv(
			"HERMES_RAR_INDEX_DIR", "",
		); err != nil {
			return err
		}

		start := time.Now()

		ordinary, err := archive.OpenCBR(filename)

		if err != nil {
			return err
		}

		ordinaryTimes = append(
			ordinaryTimes, elapsed(start),
		)

		ordinary.Close()

		cache, err := os.MkdirTemp(parent, "iteration-")

		if err != nil {
			return err
		}

		if err := os.Setenv(
			"HERMES_RAR_INDEX_DIR", cache,
		); err != nil {
			return err
		}

		start = time.Now()

		created, err := archive.OpenCBR(filename)

		if err != nil {
			return err
		}

		creationTimes = append(
			creationTimes, elapsed(start),
		)

		created.Close()

		if !archive.RARIndexPresent(filename) {
			return fmt.Errorf("persistent index not created")
		}

		entries, err := os.ReadDir(cache)

		if err != nil {
			return err
		}

		if len(entries) != 1 {
			return fmt.Errorf("unexpected cache file count")
		}

		indexPath := filepath.Join(
			cache, entries[0].Name(),
		)

		before, err := os.Stat(indexPath)

		if err != nil {
			return err
		}

		start = time.Now()

		restored, err := archive.OpenCBR(filename)

		if err != nil {
			return err
		}

		restoreTimes = append(
			restoreTimes, elapsed(start),
		)

		if restored.PageCount() != count {
			restored.Close()
			return fmt.Errorf("page count mismatch")
		}

		after, err := os.Stat(indexPath)

		if err != nil {
			restored.Close()
			return err
		}

		if !os.SameFile(before, after) ||
			!before.ModTime().Equal(after.ModTime()) ||
			before.Size() != after.Size() {
			restored.Close()
			return fmt.Errorf("index was rebuilt instead of reused")
		}

		start = time.Now()

		actual, err := pageHash(restored, 0)

		pageTimes = append(pageTimes, elapsed(start))

		if err != nil {
			restored.Close()
			return err
		}

		if actual != hashes[0] {
			restored.Close()
			return fmt.Errorf("first page hash mismatch")
		}

		verified++

		// Also verify middle and last pages during
		// the first and final benchmark iterations.
		if i == 0 || i == iterations-1 {
			for _, position := range []int{count / 2, count - 1} {
				actual, err := pageHash(restored, position)

				if err != nil {
					restored.Close()
					return err
				}

				if actual != hashes[position] {
					restored.Close()
					return fmt.Errorf("page hash mismatch")
				}

				verified++
			}
		}

		restored.Close()

		if err := os.RemoveAll(cache); err != nil {
			return err
		}

		time.Sleep(20 * time.Millisecond)
	}

	fmt.Printf("Pages: %d\n", count)
	fmt.Printf("Iterations: %d\n", iterations)

	report("Ordinary RAR open", ordinaryTimes)
	report("Create persistent index", creationTimes)
	report("Restore persistent index", restoreTimes)
	report("Read + hash first page", pageTimes)

	fmt.Printf("Matching page hashes: %d\n", verified)
	fmt.Println("Engine integrity: PASS")

	return nil
}

func run() error {
	if len(os.Args) < 3 {
		return fmt.Errorf(
			"Usage: rarindex-engine-benchmark <temporary-parent> <archives...>",
		)
	}

	parent, err := os.MkdirTemp(
		os.Args[1], "rar-engine-benchmark-",
	)

	if err != nil {
		return err
	}

	defer os.RemoveAll(parent)

	fmt.Printf("Isolated cache: %s\n", parent)

	failures := 0

	for _, filename := range os.Args[2:] {
		if err := benchmark(filename, parent); err != nil {
			failures++
			fmt.Printf("FAIL | %s | %v\n", filename, err)
		}
	}

	fmt.Printf("\nBenchmark failures: %d\n", failures)

	if failures != 0 {
		return fmt.Errorf("engine benchmark failed")
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
