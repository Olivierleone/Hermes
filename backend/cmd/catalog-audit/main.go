package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"hermes/internal/readinglist"
)

// main audits an external CBL catalog using the production
// Hermes parser without modifying the database or archives.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: catalog-audit <catalog-directory>")
	}

	start := time.Now()

	var files int
	var valid int
	var invalid int
	var entries int
	var largest int
	var withoutRun int
	var withoutYear int
	var withoutPublisher int
	var externalReferences int
	var duplicatePositions int

	providers := make(map[string]int)

	err := filepath.WalkDir(
		os.Args[1],
		func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.IsDir() {
				if entry.Name() == ".git" {
					return filepath.SkipDir
				}

				return nil
			}

			if !entry.Type().IsRegular() ||
				!strings.EqualFold(
					filepath.Ext(path), ".cbl",
				) {
				return nil
			}

			files++

			file, err := os.Open(path)

			if err != nil {
				invalid++
				fmt.Printf("OPEN FAILED: %s: %v\n", path, err)
				return nil
			}

			list, err := readinglist.ParseCBL(file)
			file.Close()

			if err != nil {
				invalid++

				fmt.Printf(
					"PARSE FAILED: %s: %v\n",
					path, err,
				)

				return nil
			}

			valid++
			entries += len(list.Entries)

			if len(list.Entries) > largest {
				largest = len(list.Entries)
			}

			positions := make(map[int]bool)

			for _, item := range list.Entries {
				comic := item.Comic

				if comic.StartYear == nil &&
					comic.RunVolume == nil {
					withoutRun++
				}

				if comic.PublicationYear == nil {
					withoutYear++
				}

				if comic.Publisher == "" {
					withoutPublisher++
				}

				if positions[item.Position] {
					duplicatePositions++
				}

				positions[item.Position] = true

				for _, reference := range item.Databases {
					externalReferences++

					providers[reference.Name]++
				}
			}

			return nil
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	duration := time.Since(start)

	fmt.Println("\n=== HERMES CATALOG AUDIT ===")
	fmt.Printf("Files discovered: %d\n", files)
	fmt.Printf("Successfully parsed: %d\n", valid)
	fmt.Printf("Failed: %d\n", invalid)
	fmt.Printf("Reading positions: %d\n", entries)
	fmt.Printf("Largest list: %d\n", largest)
	fmt.Printf("Without run identity: %d\n", withoutRun)
	fmt.Printf("Without publication year: %d\n", withoutYear)
	fmt.Printf("Without publisher: %d\n", withoutPublisher)
	fmt.Printf("External references: %d\n", externalReferences)
	fmt.Printf("Duplicate positions: %d\n", duplicatePositions)

	fmt.Println("\n=== PROVIDERS ===")

	for name, count := range providers {
		fmt.Printf("%s: %d\n", name, count)
	}

	fmt.Println("\n=== PERFORMANCE ===")
	fmt.Printf("Total duration: %s\n", duration)

	if duration.Seconds() > 0 {
		fmt.Printf(
			"Entries per second: %.0f\n",
			float64(entries)/duration.Seconds(),
		)
	}

	if invalid > 0 || duplicatePositions > 0 {
		os.Exit(1)
	}
}
