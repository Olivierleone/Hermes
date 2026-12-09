package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"hermes/internal/archive"
)

type candidate struct {
	path string
	size int64
}

func main() {
	directory := os.Getenv("HERMES_RAR_INDEX_DIR")

	if directory == "" {
		log.Fatal("HERMES_RAR_INDEX_DIR must be configured")
	}

	if len(os.Args) < 2 {
		log.Fatal("Usage: rarindex <library roots...>")
	}

	var books []candidate
	discoveryErrors := 0

	for _, root := range os.Args[1:] {
		err := filepath.WalkDir(
			root,
			func(path string, entry fs.DirEntry, err error) error {
				if err != nil {
					discoveryErrors++
					log.Printf("Discovery error: %v", err)
					return nil
				}

				if entry.IsDir() {
					return nil
				}

				if !strings.EqualFold(
					filepath.Ext(path), ".cbr",
				) {
					return nil
				}

				info, err := entry.Info()
				if err != nil {
					discoveryErrors++
					log.Printf("Stat error: %v", err)
					return nil
				}

				if !info.Mode().IsRegular() {
					return nil
				}

				books = append(books, candidate{
					path: path,
					size: info.Size(),
				})

				return nil
			},
		)

		if err != nil {
			log.Fatal(err)
		}
	}

	if discoveryErrors != 0 {
		log.Fatal("Library inventory incomplete")
	}

	// Process the largest archives first.
	sort.SliceStable(books, func(i, j int) bool {
		return books[i].size > books[j].size
	})

	fmt.Printf("Discovered CBRs: %d\n", len(books))

	start := time.Now()

	successful := 0
	failed := 0
	solid := 0

	for i, item := range books {
		opened := time.Now()

		book, err := archive.OpenCBR(item.path)

		if err != nil {
			failed++

			fmt.Printf(
				"[%d/%d] FAILED | %s | %v\n",
				i+1, len(books), item.path, err,
			)

			continue
		}

		if book.IsSolid() {
			solid++
		}

		pages := book.PageCount()

		book.Close()

		successful++

		fmt.Printf(
			"[%d/%d] OPENED | %d pages | %.1f MiB | %s | %s\n",
			i+1,
			len(books),
			pages,
			float64(item.size)/1048576,
			time.Since(opened),
			filepath.Base(item.path),
		)

		// Limit sustained background disk pressure.
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("=== INDEXER SUMMARY ===")
	fmt.Printf("Discovered: %d\n", len(books))
	fmt.Printf("Successfully opened: %d\n", successful)
	fmt.Printf("Failed: %d\n", failed)
	fmt.Printf("Solid archives: %d\n", solid)
	fmt.Printf("Elapsed: %s\n", time.Since(start))

	entries, err := os.ReadDir(directory)
	if err != nil {
		log.Fatal(err)
	}

	indexes := 0
	var bytes int64

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".ridx" {
			continue
		}

		info, err := entry.Info()

		if err != nil || !info.Mode().IsRegular() {
			continue
		}

		indexes++
		bytes += info.Size()
	}

	fmt.Printf("Persistent index files: %d\n", indexes)
	fmt.Printf(
		"Index storage: %.2f MiB\n",
		float64(bytes)/1048576,
	)

	fmt.Println("=== INDEXING COMPLETE ===")

	if failed > 0 {
		os.Exit(2)
	}
}
