package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"hermes/internal/archive"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal(
			"Usage: rarindex-cleanup <all library roots...>",
		)
	}

	started := time.Now()

	report, err := archive.AuditRARCache(
		os.Args[1:], started,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== RAR CACHE CLEANUP DRY RUN ===")

	for _, candidate := range report.Candidates {
		fmt.Printf(
			"UNREFERENCED | %s | %d bytes | %s\n",
			candidate.Name,
			candidate.Size,
			candidate.Modified.Format(time.RFC3339),
		)
	}

	fmt.Printf(
		"Discovered comic archives: %d\n",
		report.Archives,
	)

	fmt.Printf(
		"Referenced persistent indexes: %d\n",
		report.ActiveIndexes,
	)

	fmt.Printf(
		"Referenced retry records: %d\n",
		report.ActiveRetries,
	)

	fmt.Printf(
		"Recent unreferenced files preserved: %d\n",
		report.RecentUnreferenced,
	)

	fmt.Printf(
		"Unrecognized files ignored: %d\n",
		report.IgnoredFiles,
	)

	fmt.Printf(
		"Old unreferenced candidates: %d\n",
		len(report.Candidates),
	)

	fmt.Printf(
		"Potential reclaimable bytes: %d\n",
		report.ReclaimableBytes,
	)

	fmt.Printf("Elapsed: %s\n", time.Since(started))

	fmt.Println("Deleted files: 0")
}
