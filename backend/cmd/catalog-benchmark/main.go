package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"sort"
	"time"

	"hermes/internal/database"
)

// main benchmarks populated catalog recommendations
// using an existing read-only library database.
func main() {
	path := flag.String("library", "", "Library database")
	universe := flag.String("universe", "marvel", "Universe")
	export := flag.Bool("export", false, "Export all recommendations")
	flag.Parse()

	if *path == "" {
		log.Fatal("Library database required")
	}

	uri := url.URL{
		Scheme:   "file",
		Path:     *path,
		RawQuery: "mode=ro&_pragma=query_only(1)",
	}

	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	db.SetMaxOpenConns(1)

	if *export {
		orders := make([]database.CuratedOrderSummary, 0)

		for offset := 0; ; offset += 200 {
			result, err := database.ListCuratedOrders(
				db, *universe, "", 200, offset,
			)

			if err != nil {
				log.Fatal(err)
			}

			if result.MatchingPending {
				log.Fatal("Matching pending")
			}

			orders = append(orders, result.Orders...)

			if len(orders) >= result.Total {
				break
			}

			if len(result.Orders) == 0 {
				log.Fatal("Incomplete pagination")
			}
		}

		if err := json.NewEncoder(os.Stdout).Encode(orders); err != nil {
			log.Fatal(err)
		}

		return
	}

	fmt.Println("=== OPTIMIZED CATALOG BENCHMARK ===")

	const runs = 10

	timings := make([]float64, 0, runs)
	var total float64

	for i := 0; i < runs; i++ {
		started := time.Now()

		result, err := database.ListCuratedOrders(
			db, *universe, "", 24, 0,
		)

		if err != nil {
			log.Fatal(err)
		}

		elapsed := float64(time.Since(started)) /
			float64(time.Millisecond)

		timings = append(timings, elapsed)
		total += elapsed

		fmt.Printf(
			"Run %d: %.2f ms | Orders: %d | Returned: %d | Pending: %t\n",
			i+1,
			elapsed,
			result.Total,
			len(result.Orders),
			result.MatchingPending,
		)

		if result.MatchingPending {
			log.Fatal("Catalog matching pending")
		}

		if i == 0 {
			fmt.Println("\n=== TOP FIVE RECOMMENDATIONS ===")

			for j, order := range result.Orders {
				if j >= 5 {
					break
				}

				fmt.Printf(
					"%s | %d/%d matched | %d completed\n",
					order.Name,
					order.MatchedCount,
					order.EntryCount,
					order.CompletedCount,
				)
			}

			fmt.Println()
		}
	}

	sort.Float64s(timings)

	fmt.Printf("\nAverage: %.2f ms\n", total/runs)
	fmt.Printf("Minimum: %.2f ms\n", timings[0])
	fmt.Printf("Maximum: %.2f ms\n", timings[runs-1])
	fmt.Println("READ-ONLY BENCHMARK COMPLETE")
}
