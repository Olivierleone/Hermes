package main

import (
	"fmt"
	"hermes/internal/archive"
	"io"
	"log"
	"os"
	"time"
)

// main measures CBZ indexing and first, middle and last page decompression; accepts one archive path.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: benchmark <file.cbz>")
	}

	filename := os.Args[1]

	info, err := os.Stat(filename)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== HERMES CBZ BENCHMARK ===")
	fmt.Printf("Archive: %s\n", info.Name())
	fmt.Printf("Size: %.2f MB\n", float64(info.Size())/1024/1024)

	start := time.Now()

	book, err := archive.OpenCBZ(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer book.Close()

	fmt.Printf("Indexing time: %s\n", time.Since(start))
	fmt.Printf("Total pages: %d\n", book.PageCount())

	benchmarkPage(book, 0, "First page")
	benchmarkPage(book, book.PageCount()/2, "Middle page")
	benchmarkPage(book, book.PageCount()-1, "Last page")

	fmt.Println("=== BENCHMARK COMPLETE ===")
}

// benchmarkPage measures opening and consuming a zero-based CBZ page, discarding bytes rather than writing a file; label identifies the sample.
func benchmarkPage(book *archive.CBZ, index int, label string) {
	start := time.Now()

	page, err := book.OpenPage(index)
	if err != nil {
		log.Fatal(err)
	}
	defer page.Close()

	size, err := io.Copy(io.Discard, page)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (%d): %s | %.2f MB\n",
		label,
		index+1,
		time.Since(start),
		float64(size)/1024/1024,
	)
}
