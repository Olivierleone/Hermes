package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"hermes/internal/archive"
	"hermes/internal/omnibus"
)

func main() {
	filename := flag.String("archive", "", "Local comic archive")
	output := flag.String("out", "", "JSON output path")
	workers := flag.Int("workers", 1, "Parallel scan workers")
	flag.Parse()

	if *filename == "" || *output == "" {
		log.Fatal("Both -archive and -out are required")
	}

	book, err := archive.Open(*filename)
	if err != nil {
		log.Fatal(err)
	}
	defer book.Close()

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	started := time.Now()

	result, err := omnibus.ScanParallelBenchmark(
		context.Background(),
		book,
		*workers,
		func(page, total int) {
			if page == 1 || page%10 == 0 || page == total {
				fmt.Printf(
					"Completed %d/%d | %.1f%% | %.2fs\n",
					page,
					total,
					float64(page)/float64(total)*100,
					time.Since(started).Seconds(),
				)
			}
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	scanElapsed := time.Since(started)

	selectionStart := time.Now()
	selection := omnibus.Select(result.Features)
	selectionElapsed := time.Since(selectionStart)

	runtime.ReadMemStats(&after)

	report := map[string]any{
		"archive":         *filename,
		"version":         result.Version,
		"pages":           book.PageCount(),
		"features":        result.Features,
		"candidates":      selection.Candidates,
		"skipped":         result.Skipped,
		"complete":        result.Complete,
		"scanMs":          scanElapsed.Milliseconds(),
		"selectionMs":     selectionElapsed.Milliseconds(),
		"totalAllocBytes": after.TotalAlloc - before.TotalAlloc,
		"heapAllocBytes":  after.HeapAlloc,
		"workers":         *workers,
		"numCPU":          runtime.NumCPU(),
	}

	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(*output, encoded, 0600); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Pages: %d\n", book.PageCount())
	fmt.Printf("Candidates: %d\n", len(selection.Candidates))
	fmt.Printf("Skipped: %d\n", len(result.Skipped))
	fmt.Printf("Native scan: %.3fs\n", scanElapsed.Seconds())
	fmt.Printf("Selection: %.3fs\n", selectionElapsed.Seconds())
	fmt.Printf("Total allocated: %.2f MiB\n",
		float64(after.TotalAlloc-before.TotalAlloc)/1048576)
	fmt.Printf("Heap at completion: %.2f MiB\n",
		float64(after.HeapAlloc)/1048576)
	fmt.Printf("Saved: %s\n", *output)
}
