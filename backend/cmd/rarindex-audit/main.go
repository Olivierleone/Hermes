package main

import (
	"encoding/hex"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nwaples/rardecode/v2"
	"hermes/internal/archive"
)

func signature(filename string) string {
	file, err := os.Open(filename)
	if err != nil {
		return err.Error()
	}

	defer file.Close()

	var header [16]byte

	n, err := file.Read(header[:])

	if n == 0 && err != nil {
		return err.Error()
	}

	return hex.EncodeToString(header[:n])
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: rarindex-audit <library roots...>")
	}

	if os.Getenv("HERMES_RAR_INDEX_DIR") == "" {
		log.Fatal("Index directory not configured")
	}

	total := 0
	present := 0
	missing := 0
	eligible := 0
	failed := 0
	discoveryErrors := 0

	reasons := make(map[string]int)

	started := time.Now()

	for _, root := range os.Args[1:] {
		err := filepath.WalkDir(
			root,
			func(filename string, entry fs.DirEntry, err error) error {
				if err != nil {
					discoveryErrors++
					log.Printf("Discovery error: %v", err)
					return nil
				}

				if entry.IsDir() ||
					!entry.Type().IsRegular() ||
					!strings.EqualFold(
						filepath.Ext(filename), ".cbr",
					) {
					return nil
				}

				total++

				if archive.RARIndexPresent(filename) {
					present++
					return nil
				}

				missing++

				start := time.Now()

				files, err := rardecode.List(filename)

				if err != nil {
					failed++

					reasons["decoder-list-failed"]++

					fmt.Printf(
						"FAILED | %s | %v | Signature=%s\n",
						filename,
						err,
						signature(filename),
					)

					return nil
				}

				_, err = rardecode.EncodeHermesIndex(
					filename, files,
				)

				if err != nil {
					reason := err.Error()

					reasons[reason]++

					fmt.Printf(
						"UNINDEXED | %s | %s | %s\n",
						filepath.Base(filename),
						reason,
						time.Since(start),
					)
				} else {
					eligible++

					fmt.Printf(
						"ELIGIBLE WITHOUT INDEX | %s\n",
						filename,
					)
				}

				time.Sleep(50 * time.Millisecond)

				return nil
			},
		)

		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("=== COMPATIBILITY SUMMARY ===")

	fmt.Printf("Archives: %d\n", total)
	fmt.Printf("Existing indexes: %d\n", present)
	fmt.Printf("Missing indexes: %d\n", missing)
	fmt.Printf("Eligible without index: %d\n", eligible)
	fmt.Printf("Decoder listing failures: %d\n", failed)
	fmt.Printf("Discovery errors: %d\n", discoveryErrors)

	keys := make([]string, 0, len(reasons))

	for reason := range reasons {
		keys = append(keys, reason)
	}

	sort.Slice(keys, func(i, j int) bool {
		return reasons[keys[i]] > reasons[keys[j]]
	})

	for _, reason := range keys {
		fmt.Printf(
			"%d | %s\n",
			reasons[reason], reason,
		)
	}

	fmt.Printf("Elapsed: %s\n", time.Since(started))

	if discoveryErrors != 0 {
		os.Exit(2)
	}
}
