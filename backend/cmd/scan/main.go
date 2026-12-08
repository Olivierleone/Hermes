package main

import (
	"fmt"
	"hermes/internal/scanner"
	"log"
	"os"
	"sort"
	"time"
)

// main discovers books under the supplied directory and reports format counts, size and scanning throughput without modifying the database.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: hermes-scan <library-folder>")
	}

	start := time.Now()

	books, err := scanner.Scan(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	elapsed := time.Since(start)

	var totalSize int64
	formats := make(map[string]int)

	for _, book := range books {
		totalSize += book.Size
		formats[book.Format]++
	}

	fmt.Println("=== HERMES LIBRARY SCAN ===")
	fmt.Printf("Library: %s\n", os.Args[1])
	fmt.Printf("Books discovered: %d\n", len(books))
	fmt.Printf("Library size: %.2f GiB\n", float64(totalSize)/1073741824)
	fmt.Printf("Scan duration: %s\n", elapsed)

	fmt.Println("\n--- Formats ---")

	keys := make([]string, 0, len(formats))

	for format := range formats {
		keys = append(keys, format)
	}

	sort.Strings(keys)

	for _, format := range keys {
		fmt.Printf("%s: %d books\n", format, formats[format])
	}

	fmt.Printf("\nBooks per second: %.2f\n",
		float64(len(books))/elapsed.Seconds())

	fmt.Println("=== SCAN COMPLETE ===")
}
