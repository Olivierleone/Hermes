package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"hermes/internal/archive"
)

// main measures RAR indexing and selected page reads, including a repeat of the first page; reports solid compression.
func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: cbrbenchmark <file.cbr>")
	}

	filename := os.Args[1]

	start := time.Now()

	book, err := archive.OpenCBR(filename)
	if err != nil {
		log.Fatal(err)
	}

	defer book.Close()

	indexTime := time.Since(start)

	fmt.Println("=== HERMES CBR BENCHMARK ===")
	fmt.Printf("File: %s\n", filename)
	fmt.Printf("Pages: %d\n", book.PageCount())
	fmt.Printf("Solid compression: %t\n", book.IsSolid())
	fmt.Printf("Index time: %s\n", indexTime)

	targets := []int{
		0,
		book.PageCount() / 2,
		book.PageCount() - 1,
		0,
	}

	for _, index := range targets {
		start := time.Now()

		page, err := book.OpenPage(index)
		if err != nil {
			log.Printf("Page error: %v", err)
			continue
		}

		name, _ := book.PageName(index)
		size, err := io.Copy(io.Discard, page)
		page.Close()

		if err != nil {
			log.Printf("Read error: %v", err)
			continue
		}

		fmt.Printf(
			"Page %d | %s | %.2f MB | %s\n",
			index+1,
			name,
			float64(size)/1048576,
			time.Since(start),
		)
	}
}
