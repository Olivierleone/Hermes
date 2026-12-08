package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"hermes/internal/database"
)

// main synchronizes a registered library using its configured root.
// The command accepts a database path and library ID instead of
// an arbitrary directory, preventing accidental cross-library imports.
func main() {
	if len(os.Args) != 3 {
		log.Fatal("Usage: hermes-import <database-file> <library-id>")
	}

	dbPath := os.Args[1]
	libraryID := os.Args[2]

	start := time.Now()

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	library, err := database.GetLibrary(db, libraryID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== HERMES LIBRARY IMPORT ===")
	fmt.Printf("Library: %s\n", library.Name)
	fmt.Printf("Library ID: %s\n", library.ID)
	fmt.Printf("Root: %s\n", library.RootPath)

	result, err := database.ScanRegisteredLibrary(
		db, libraryID,
	)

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

	fmt.Printf("\nDiscovery: %d ms\n", result.DiscoveryMS)
	fmt.Printf("Synchronization: %d ms\n", result.SyncMS)
	fmt.Printf("Total duration: %s\n", time.Since(start))

	fmt.Println("=== IMPORT COMPLETE ===")
}
