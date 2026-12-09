package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"hermes/internal/database"
	"hermes/internal/readinglist"
)

// main builds a persistent reading-order catalog using
// the native Hermes CBL parser.
//
// This offline maintenance command must not run against
// an actively serving library database.
func main() {
	if len(os.Args) != 4 {
		log.Fatal(
			"Usage: catalog-index <database> <catalog-directory> <version>",
		)
	}

	start := time.Now()

	dbPath := os.Args[1]

	root, err := filepath.Abs(os.Args[2])

	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Open(dbPath)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	source := database.CatalogSource{
		ID:        "dieseltech-cbl",
		Name:      "CBL ReadingLists",
		Reference: "https://github.com/DieselTech/CBL-ReadingLists",
		Version:   os.Args[3],
	}

	result, err := database.IndexCatalog(
		db, source,
		func(yield func(database.CatalogReadingList) error) error {
			return filepath.WalkDir(
				root,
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

					file, err := os.Open(path)

					if err != nil {
						return err
					}

					parsed, err := readinglist.ParseCBL(file)

					file.Close()

					if err != nil {
						return fmt.Errorf("%s: %w", path, err)
					}

					relative, err := filepath.Rel(root, path)

					if err != nil {
						return err
					}

					relative = filepath.ToSlash(relative)

					parts := strings.Split(relative, "/")

					publisherHint := ""

					if len(parts) > 1 && parts[0] != "Other" {
						publisherHint = parts[0]
					}

					list := database.CatalogReadingList{
						Path:          relative,
						Name:          parsed.Name,
						Description:   parsed.Description,
						PublisherHint: publisherHint,
						StartYear:     parsed.StartYear,
						Entries: make(
							[]database.CBLImportEntry,
							0, len(parsed.Entries),
						),
					}

					for _, item := range parsed.Entries {
						external, err := json.Marshal(
							item.Databases,
						)

						if err != nil {
							return err
						}

						list.Entries = append(
							list.Entries,
							database.CBLImportEntry{
								Comic:              item.Comic,
								ExternalReferences: external,
								RawVolume:          item.RawVolume,
								RawYear:            item.RawYear,
							},
						)
					}

					return yield(list)
				},
			)
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	duration := time.Since(start)

	fmt.Println("\n=== HERMES CATALOG INDEX ===")

	fmt.Printf("Reading lists: %d\n", result.Lists)
	fmt.Printf("Reading positions: %d\n", result.Entries)
	fmt.Printf("Distinct source identities: %d\n", result.UniqueComics)

	fmt.Printf(
		"Repeated positions: %d\n",
		result.Entries-result.UniqueComics,
	)

	if result.Entries > 0 {
		fmt.Printf(
			"Deduplication: %.2f%%\n",
			100*(1-float64(result.UniqueComics)/
				float64(result.Entries)),
		)
	}

	fmt.Printf("Total duration: %s\n", duration)

	if duration.Seconds() > 0 {
		fmt.Printf(
			"Indexed positions per second: %.0f\n",
			float64(result.Entries)/duration.Seconds(),
		)
	}

	// Check committed foreign-key integrity.
	rows, err := db.Query("PRAGMA foreign_key_check")

	if err != nil {
		log.Fatal(err)
	}

	invalid := rows.Next()
	checkErr := rows.Err()
	rows.Close()

	if checkErr != nil {
		log.Fatal(checkErr)
	}

	if invalid {
		log.Fatal("Foreign key integrity check failed")
	}

	fmt.Println("Foreign key integrity: PASS")

	if err := db.Close(); err != nil {
		log.Fatal(err)
	}

	info, err := os.Stat(dbPath)

	if err == nil {
		fmt.Printf(
			"Database size: %.2f MiB\n",
			float64(info.Size())/1048576,
		)
	}
}
