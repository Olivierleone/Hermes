package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"hermes/internal/archive"
)

func permitted(filename string) bool {
	if !filepath.IsAbs(filename) ||
		!strings.EqualFold(filepath.Ext(filename), ".cbr") {
		return false
	}

	resolved, err := filepath.EvalSymlinks(filename)

	if err != nil || resolved != filepath.Clean(filename) {
		return false
	}

	for _, root := range []string{
		"/volume2/Comics",
		"/volume2/Manga",
	} {
		relative, err := filepath.Rel(root, resolved)

		if err == nil &&
			relative != "." &&
			relative != ".." &&
			!strings.HasPrefix(
				relative, ".."+string(os.PathSeparator),
			) &&
			!filepath.IsAbs(relative) {
			return true
		}
	}

	return false
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: rarindex-fill <compatibility-audit-log>")
	}

	if os.Getenv("HERMES_RAR_INDEX_DIR") == "" {
		log.Fatal("Persistent index directory required")
	}

	input, err := os.Open(os.Args[1])

	if err != nil {
		log.Fatal(err)
	}

	defer input.Close()

	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	const prefix = "ELIGIBLE WITHOUT INDEX | "

	candidates := make([]string, 0)
	seen := make(map[string]bool)

	for scanner.Scan() {
		line := scanner.Text()

		if !strings.HasPrefix(line, prefix) {
			continue
		}

		filename := strings.TrimPrefix(line, prefix)

		if seen[filename] {
			continue
		}

		seen[filename] = true
		candidates = append(candidates, filename)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	if len(candidates) == 0 {
		log.Fatal("No eligible candidates")
	}

	fmt.Printf("Eligible candidates: %d\n", len(candidates))

	created := 0
	reused := 0
	failed := 0

	started := time.Now()

	for i, filename := range candidates {
		if !permitted(filename) {
			failed++
			fmt.Printf("REJECTED | %s\n", filename)
			continue
		}

		if archive.RARIndexPresent(filename) {
			reused++
			continue
		}

		start := time.Now()

		book, err := archive.OpenCBR(filename)

		if err != nil {
			failed++

			fmt.Printf(
				"FAILED | %s | %v\n",
				filename, err,
			)

			continue
		}

		pages := book.PageCount()
		book.Close()

		if !archive.RARIndexPresent(filename) {
			failed++

			fmt.Printf(
				"INDEX NOT SAVED | %s\n",
				filename,
			)

			continue
		}

		created++

		fmt.Printf(
			"[%d/%d] INDEXED | %d pages | %s | %s\n",
			i+1,
			len(candidates),
			pages,
			time.Since(start),
			filepath.Base(filename),
		)

		time.Sleep(50 * time.Millisecond)
	}

	fmt.Println("=== INCREMENTAL INDEX SUMMARY ===")
	fmt.Printf("Candidates: %d\n", len(candidates))
	fmt.Printf("New indexes: %d\n", created)
	fmt.Printf("Reused indexes: %d\n", reused)
	fmt.Printf("Failed: %d\n", failed)
	fmt.Printf("Elapsed: %s\n", time.Since(started))

	if failed != 0 {
		os.Exit(2)
	}
}
