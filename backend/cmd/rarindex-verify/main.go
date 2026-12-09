package main

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/nwaples/rardecode/v2"
)

const maxPageBytes = 128 * 1024 * 1024

func imageEntry(file *rardecode.File) bool {
	if file.IsDir {
		return false
	}

	switch strings.ToLower(filepath.Ext(file.Name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp", ".avif":
		return true
	}

	return false
}

func pageHash(file *rardecode.File) ([32]byte, error) {
	var result [32]byte

	reader, err := file.Open()

	if err != nil {
		return result, err
	}

	defer reader.Close()

	hash := sha256.New()

	size, err := io.Copy(
		hash,
		io.LimitReader(reader, maxPageBytes+1),
	)

	if err != nil {
		return result, err
	}

	if size > maxPageBytes {
		return result, fmt.Errorf("page exceeds limit")
	}

	if size != file.UnPackedSize {
		return result, fmt.Errorf("page size mismatch")
	}

	copy(result[:], hash.Sum(nil))

	return result, nil
}

func verify(filename string) (int, int, error) {
	original, err := rardecode.List(filename)

	if err != nil {
		return 0, 0, err
	}

	data, err := rardecode.EncodeHermesIndex(
		filename, original,
	)

	if err != nil {
		return 0, 0, err
	}

	restored, err := rardecode.RestoreHermesIndex(
		filename, data,
	)

	if err != nil {
		return 0, 0, err
	}

	if len(original) != len(restored) {
		return 0, 0, fmt.Errorf("entry count mismatch")
	}

	directories := 0
	images := make([]int, 0)

	for i, entry := range original {
		if !reflect.DeepEqual(
			entry.FileHeader,
			restored[i].FileHeader,
		) {
			return 0, 0, fmt.Errorf(
				"header mismatch: %s", entry.Name,
			)
		}

		if entry.IsDir {
			directories++
		}

		if imageEntry(entry) {
			images = append(images, i)
		}
	}

	if directories == 0 || len(images) == 0 {
		return 0, 0, fmt.Errorf(
			"expected directories and images",
		)
	}

	positions := []int{
		0,
		len(images) / 2,
		len(images) - 1,
	}

	seen := make(map[int]bool)
	verified := 0

	for _, position := range positions {
		index := images[position]

		if seen[index] {
			continue
		}

		seen[index] = true

		expected, err := pageHash(original[index])

		if err != nil {
			return directories, verified, err
		}

		actual, err := pageHash(restored[index])

		if err != nil {
			return directories, verified, err
		}

		if expected != actual {
			return directories, verified, fmt.Errorf(
				"SHA256 mismatch: %s",
				original[index].Name,
			)
		}

		verified++
	}

	return directories, verified, nil
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: rarindex-verify <audit-log>")
	}

	file, err := os.Open(os.Args[1])

	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	const prefix = "ELIGIBLE WITHOUT INDEX | "

	candidates := make([]string, 0)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, prefix) {
			candidates = append(
				candidates,
				strings.TrimPrefix(line, prefix),
			)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	if len(candidates) == 0 {
		log.Fatal("No eligible archives found")
	}

	selected := make([]string, 0, 40)

	for i, filename := range candidates {
		if i < 10 {
			selected = append(selected, filename)
		}
	}

	remaining := candidates[len(selected):]

	if len(remaining) <= 30 {
		selected = append(selected, remaining...)
	} else {
		for i := 0; i < 30; i++ {
			position := i * (len(remaining) - 1) / 29

			selected = append(
				selected,
				remaining[position],
			)
		}
	}

	passed := 0
	failed := 0
	totalPages := 0
	totalDirectories := 0

	started := time.Now()

	for _, filename := range selected {
		directories, pages, err := verify(filename)

		if err != nil {
			failed++

			fmt.Printf(
				"FAIL | %s | %v\n",
				filename, err,
			)

			continue
		}

		passed++
		totalPages += pages
		totalDirectories += directories

		fmt.Printf(
			"PASS | %d directories | %d page hashes | %s\n",
			directories,
			pages,
			filepath.Base(filename),
		)

		time.Sleep(50 * time.Millisecond)
	}

	fmt.Println("=== REAL ARCHIVE VERIFICATION SUMMARY ===")
	fmt.Printf("Eligible candidates: %d\n", len(candidates))
	fmt.Printf("Sampled archives: %d\n", len(selected))
	fmt.Printf("Passed archives: %d\n", passed)
	fmt.Printf("Failed archives: %d\n", failed)
	fmt.Printf("Verified directories: %d\n", totalDirectories)
	fmt.Printf("Matching page hashes: %d\n", totalPages)
	fmt.Printf("Elapsed: %s\n", time.Since(started))

	if failed != 0 {
		os.Exit(2)
	}
}
