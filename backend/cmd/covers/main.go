package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/pprof"
	"sync"
	"sync/atomic"
	"time"

	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// main generates missing cached covers using 1 to 8 workers and an optional book limit; reports generation statistics.
func main() {
	workers := flag.Int("workers", 4, "Number of concurrent workers")
	limit := flag.Int("limit", 0, "Maximum number of books to process")

	cpuProfile := flag.String(
		"cpuprofile", "",
		"Optional CPU profile output file",
	)

	flag.Parse()

	if flag.NArg() != 2 {
		log.Fatal("Usage: hermes-covers [-workers 4] [-limit 0] <database> <cache-directory>")
	}

	if *workers < 1 || *workers > 8 {
		log.Fatal("Worker count must be between 1 and 8")
	}

	if *limit < 0 {
		log.Fatal("Limit cannot be negative")
	}

	dbPath := flag.Arg(0)
	cacheDir := filepath.Join(flag.Arg(1), "covers")

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		log.Fatal(err)
	}

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	books := make([]database.BookRecord, 0)

	for offset := 0; ; offset += 500 {
		result, err := database.ListBooks(
			db, "", "", 500, offset,
		)

		if err != nil {
			log.Fatal(err)
		}

		for _, book := range result.Books {
			if archive.IsSupported(book.Format) {
				books = append(books, book)
			}
		}

		if offset+len(result.Books) >= result.Total {
			break
		}
	}

	if *limit > 0 && len(books) > *limit {
		books = books[:*limit]
	}

	// Record CPU usage only when explicitly requested.
	if *cpuProfile != "" {
		profile, err := os.Create(*cpuProfile)
		if err != nil {
			log.Fatal(err)
		}

		if err := pprof.StartCPUProfile(profile); err != nil {
			profile.Close()
			log.Fatal(err)
		}

		defer func() {
			pprof.StopCPUProfile()
			profile.Close()
		}()
	}

	total := len(books)
	start := time.Now()

	var generated atomic.Int64
	var skipped atomic.Int64
	var failed atomic.Int64
	var processed atomic.Int64

	jobs := make(chan database.BookRecord)
	var wg sync.WaitGroup

	fmt.Println("=== HERMES PARALLEL COVER GENERATOR ===")
	fmt.Printf("Books: %d\n", total)
	fmt.Printf("Workers: %d\n", *workers)
	fmt.Printf("Cache: %s\n\n", cacheDir)

	for worker := 0; worker < *workers; worker++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for book := range jobs {
				filename := fmt.Sprintf(
					"%s-%d-%d-v1-600.jpg",
					book.ID,
					book.Modified,
					book.Size,
				)

				destination := filepath.Join(
					cacheDir, filename,
				)

				if info, err := os.Stat(destination); err == nil &&
					info.Size() > 0 {

					skipped.Add(1)
					processed.Add(1)
					continue
				}

				pageStart := time.Now()
				err := generate(book, destination)

				if err != nil {
					failed.Add(1)
					current := processed.Add(1)

					log.Printf(
						"[%d/%d] FAILED | %s | %v",
						current, total, book.Title, err,
					)

					continue
				}

				generated.Add(1)
				current := processed.Add(1)

				log.Printf(
					"[%d/%d] GENERATED | %s | %s",
					current, total, book.Title,
					time.Since(pageStart),
				)
			}
		}()
	}

	for _, book := range books {
		jobs <- book
	}

	close(jobs)
	wg.Wait()

	duration := time.Since(start)

	fmt.Println("\n=== GENERATION COMPLETE ===")
	fmt.Printf("Total: %d\n", total)
	fmt.Printf("Workers: %d\n", *workers)
	fmt.Printf("Generated: %d\n", generated.Load())
	fmt.Printf("Skipped: %d\n", skipped.Load())
	fmt.Printf("Failed: %d\n", failed.Load())
	fmt.Printf("Duration: %s\n", duration)
	fmt.Printf(
		"Generated covers/sec: %.2f\n",
		float64(generated.Load())/duration.Seconds(),
	)
}

// generate opens the archive described by record, generates a cover at destination and closes the archive; returns any opening or generation error.
func generate(
	record database.BookRecord,
	destination string,
) error {
	book, err := archive.Open(record.Path)
	if err != nil {
		return err
	}
	defer book.Close()

	return thumbnail.GenerateFromBook(book, destination)
}
