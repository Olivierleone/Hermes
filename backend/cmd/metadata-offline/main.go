package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"hermes/internal/offline"
)

// main benchmarks exact-title and reprint lookups
// against an existing offline metadata snapshot.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: metadata-offline <metadata.db>")
	}

	started := time.Now()

	provider, err := offline.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	defer provider.Close()

	fmt.Printf("Snapshot: %s\n", provider.Snapshot)
	fmt.Printf("Provider open: %s\n", time.Since(started))

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)

	defer cancel()

	titles := []string{
		"Absolute Carnage Omnibus",
		"House of M Omnibus",
		"King in Black Omnibus",
		"Ultimate X-Men Omnibus",
		"Star Wars",
	}

	for _, title := range titles {
		fmt.Printf("\n=== %s ===\n", title)

		before := time.Now()

		editions, err := provider.FindEditions(
			ctx, title, 100,
		)

		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf(
			"Candidates: %d | Lookup: %s\n",
			len(editions), time.Since(before),
		)

		if title == "Star Wars" {
			for index, edition := range editions {
				if index >= 8 {
					break
				}

				fmt.Printf(
					"  ID %d | Series %d | %s #%s | %s | %s\n",
					edition.ID, edition.SeriesID,
					edition.Series, edition.Number,
					edition.Date, edition.Publisher,
				)
			}

			continue
		}

		for _, edition := range editions {
			before := time.Now()

			links, err := provider.ListReprints(
				ctx, edition.ID,
			)

			if err != nil {
				log.Fatal(err)
			}

			whole := make(map[int64]bool)
			partial := make(map[int64]bool)

			for _, link := range links {
				if link.WholeIssue {
					whole[link.OriginIssueID] = true
				} else {
					partial[link.OriginIssueID] = true
				}
			}

			fmt.Printf(
				"\nID %d | %s #%s | %s | %s\n",
				edition.ID, edition.Series,
				edition.Number, edition.Date,
				edition.Publisher,
			)

			if edition.VariantOfID != nil {
				fmt.Printf(
					"  Variant of: %d\n",
					*edition.VariantOfID,
				)
			}

			fmt.Printf(
				"  Whole-issue links: %d\n",
				len(whole),
			)

			fmt.Printf(
				"  Story-level issue links: %d\n",
				len(partial),
			)

			fmt.Printf(
				"  Reprint lookup: %s\n",
				time.Since(before),
			)

			for index, link := range links {
				if index >= 6 {
					break
				}

				fmt.Printf(
					"    %s #%s | %s | Whole: %t | Notes: %q\n",
					link.Series, link.Number,
					link.Date, link.WholeIssue,
					link.Notes,
				)
			}
		}
	}

	fmt.Println("\nOFFLINE METADATA PROVIDER VERIFIED")
}
