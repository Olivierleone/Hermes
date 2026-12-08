package main

import (
	"fmt"
	"hermes/internal/database"
	"hermes/internal/scanner"
	"log"
	"os"
	"time"
)

// main scans a single library root and synchronizes its database; refuses an empty scan to prevent mass unavailability.
func main() {
	if len(os.Args) != 3 {
		log.Fatal("Usage: hermes-import <library-folder> <database-file>")
	}

	root := os.Args[1]
	dbPath := os.Args[2]

	start := time.Now()

	fmt.Println("=== HERMES LIBRARY IMPORT ===")

	scanStart := time.Now()

	books, err := scanner.Scan(root)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Discovered: %d books\n", len(books))
	fmt.Printf("Discovery time: %s\n", time.Since(scanStart))

	if len(books) == 0 {
		log.Fatal("Empty library detected. Import cancelled for safety.")
	}

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	syncStart := time.Now()

	result, err := database.SyncLibrary(db, books)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n--- Synchronization ---")
	fmt.Printf("Total:     %d\n", result.Total)
	fmt.Printf("Added:     %d\n", result.Added)
	fmt.Printf("Updated:   %d\n", result.Updated)
	fmt.Printf("Unchanged: %d\n", result.Unchanged)
	fmt.Printf("Missing:   %d\n", result.Missing)
	fmt.Printf("Restored:  %d\n", result.Restored)

	fmt.Printf("\nDatabase: %s\n", dbPath)
	fmt.Printf("Synchronization time: %s\n", time.Since(syncStart))
	fmt.Printf("Total duration: %s\n", time.Since(start))

	fmt.Println("=== IMPORT COMPLETE ===")
}
