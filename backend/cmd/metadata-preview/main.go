package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/metadata"
)

// PreviewStats tracks extraction and grouping statistics.
type PreviewStats struct {
	Total     int
	Embedded  int
	Filename  int
	Grouped   int
	Ungrouped int
	Warnings  int
	Failed    int
}

// PreviewSeries represents a proposed series and its book count.
type PreviewSeries struct {
	Series database.SeriesRecord
	Count  int
}

// openReadOnly opens an existing SQLite database without
// executing migrations or permitting database writes.
func openReadOnly(filename string) (*sql.DB, error) {
	absolute, err := filepath.Abs(filename)
	if err != nil {
		return nil, err
	}

	uri := url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absolute),
	}

	if !strings.HasPrefix(uri.Path, "/") {
		uri.Path = "/" + uri.Path
	}

	query := uri.Query()
	query.Set("mode", "ro")
	uri.RawQuery = query.Encode()

	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec("PRAGMA query_only=ON"); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// previewLibrary analyzes available archives sequentially
// to avoid unnecessary disk contention on HDD-based systems.
func previewLibrary(
	db *sql.DB,
	library database.Library,
	limit int,
) (PreviewStats, error) {
	var stats PreviewStats

	groups := make(map[string]*PreviewSeries)

	start := time.Now()

	fmt.Printf("\n=== LIBRARY: %s ===\n", library.Name)

	for offset := 0; ; offset += 500 {
		page, err := database.ListBooks(
			db, "", "", 500, offset, "", library.ID,
		)

		if err != nil {
			return stats, err
		}

		for _, book := range page.Books {
			if !archive.IsSupported(book.Format) {
				continue
			}

			if limit > 0 && stats.Total >= limit {
				break
			}

			stats.Total++

			result, err := metadata.PrepareAuthorizedMetadata(
				db, book,
			)

			if err != nil {
				stats.Failed++

				fmt.Printf(
					"FAILED | %q | %v\n",
					book.RelativePath, err,
				)

				continue
			}

			switch result.Metadata.Source {
			case database.MetadataSourceComicInfo:
				stats.Embedded++
			default:
				stats.Filename++
			}

			if len(result.Context.Warnings) > 0 {
				stats.Warnings++

				fmt.Printf(
					"WARNING | %q | %q\n",
					book.RelativePath,
					result.Context.Warnings,
				)
			}

			if result.Series == nil {
				stats.Ungrouped++

				fmt.Printf(
					"UNGROUPED | %q\n",
					book.RelativePath,
				)
			} else {
				stats.Grouped++

				group := groups[result.Series.ID]

				if group == nil {
					group = &PreviewSeries{
						Series: *result.Series,
					}

					groups[result.Series.ID] = group
				}

				group.Count++
			}

			if stats.Total%100 == 0 {
				fmt.Printf(
					"Progress: %d/%d | %.2f books/sec\n",
					stats.Total,
					library.BookCount,
					float64(stats.Total)/time.Since(start).Seconds(),
				)
			}
		}

		if limit > 0 && stats.Total >= limit {
			break
		}

		if len(page.Books) == 0 ||
			offset+len(page.Books) >= page.Total {
			break
		}
	}

	duration := time.Since(start)

	printSeries(groups)

	fmt.Printf("\n--- %s SUMMARY ---\n", library.Name)
	fmt.Printf("Processed: %d\n", stats.Total)
	fmt.Printf("Embedded metadata: %d\n", stats.Embedded)
	fmt.Printf("Filename metadata: %d\n", stats.Filename)
	fmt.Printf("Grouped books: %d\n", stats.Grouped)
	fmt.Printf("Ungrouped books: %d\n", stats.Ungrouped)
	fmt.Printf("Unique series: %d\n", len(groups))
	fmt.Printf("Books with warnings: %d\n", stats.Warnings)
	fmt.Printf("Failed: %d\n", stats.Failed)
	fmt.Printf("Duration: %s\n", duration)
	fmt.Printf(
		"Books/sec: %.2f\n",
		float64(stats.Total)/duration.Seconds(),
	)

	return stats, nil
}

// printSeries reports proposed series in descending book
// count order with deterministic ordering for equal counts.
func printSeries(groups map[string]*PreviewSeries) {
	ordered := make([]*PreviewSeries, 0, len(groups))

	for _, group := range groups {
		ordered = append(ordered, group)
	}

	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Count != ordered[j].Count {
			return ordered[i].Count > ordered[j].Count
		}

		return ordered[i].Series.ID < ordered[j].Series.ID
	})

	fmt.Println("\n--- PROPOSED SERIES ---")

	for _, group := range ordered {
		year := "unknown"
		run := "unknown"

		if group.Series.StartYear != nil {
			year = fmt.Sprint(*group.Series.StartYear)
		}

		if group.Series.RunVolume != nil {
			run = fmt.Sprint(*group.Series.RunVolume)
		}

		fmt.Printf(
			"%4d books | %q | Year: %s | Run: %s | Publisher: %q | ID: %s\n",
			group.Count,
			group.Series.Name,
			year,
			run,
			group.Series.Publisher,
			group.Series.ID,
		)
	}
}

// main runs the read-only metadata preview for registered
// libraries and reports extraction and grouping statistics.
func main() {
	limit := flag.Int(
		"limit", 0,
		"Maximum archives per library; zero means all",
	)

	flag.Parse()

	if flag.NArg() != 1 || *limit < 0 {
		log.Fatal(
			"Usage: metadata-preview [-limit 0] <database>",
		)
	}

	db, err := openReadOnly(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	libraries, err := database.ListLibraries(db)
	if err != nil {
		log.Fatal(err)
	}

	start := time.Now()
	var total PreviewStats

	fmt.Println("=== HERMES METADATA PREVIEW ===")
	fmt.Println("Mode: READ ONLY")
	fmt.Println("Workers: 1")

	for _, library := range libraries {
		stats, err := previewLibrary(
			db, library, *limit,
		)

		if err != nil {
			log.Fatal(err)
		}

		total.Total += stats.Total
		total.Embedded += stats.Embedded
		total.Filename += stats.Filename
		total.Grouped += stats.Grouped
		total.Ungrouped += stats.Ungrouped
		total.Warnings += stats.Warnings
		total.Failed += stats.Failed
	}

	duration := time.Since(start)

	fmt.Println("\n=== PREVIEW COMPLETE ===")
	fmt.Printf("Processed: %d\n", total.Total)
	fmt.Printf("Embedded: %d\n", total.Embedded)
	fmt.Printf("Filename: %d\n", total.Filename)
	fmt.Printf("Grouped: %d\n", total.Grouped)
	fmt.Printf("Ungrouped: %d\n", total.Ungrouped)
	fmt.Printf("Warnings: %d\n", total.Warnings)
	fmt.Printf("Failed: %d\n", total.Failed)
	fmt.Printf("Duration: %s\n", duration)
	fmt.Printf(
		"Books/sec: %.2f\n",
		float64(total.Total)/duration.Seconds(),
	)
}
