package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/nwaples/rardecode/v2"
)

const maxPageBytes = 128 * 1024 * 1024

type pageResult struct {
	hash string
	size int64
	err  error
}

func readPage(file *rardecode.File) pageResult {
	reader, err := file.Open()

	if err != nil {
		return pageResult{err: err}
	}

	hash := sha256.New()

	size, err := io.Copy(
		hash,
		io.LimitReader(reader, maxPageBytes+1),
	)

	closeErr := reader.Close()

	if err == nil {
		err = closeErr
	}

	if err == nil && size > maxPageBytes {
		err = fmt.Errorf("page exceeds size limit")
	}

	if err == nil && size != file.UnPackedSize {
		err = fmt.Errorf("unpacked size mismatch")
	}

	return pageResult{
		hash: fmt.Sprintf("%x", hash.Sum(nil)),
		size: size,
		err:  err,
	}
}

func isImage(file *rardecode.File) bool {
	if file.IsDir {
		return false
	}

	switch strings.ToLower(filepath.Ext(file.Name)) {
	case ".jpg", ".jpeg", ".png", ".webp",
		".gif", ".bmp", ".avif":
		return true
	}

	return false
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: rarindex-diagnose <archive>")
	}

	filename := os.Args[1]

	original, err := rardecode.List(filename)

	if err != nil {
		log.Fatal(err)
	}

	data, err := rardecode.EncodeHermesIndex(
		filename, original,
	)

	if err != nil {
		log.Fatal(err)
	}

	restored, err := rardecode.RestoreHermesIndex(
		filename, data,
	)

	if err != nil {
		log.Fatal(err)
	}

	if len(original) != len(restored) {
		log.Fatal("Entry count mismatch")
	}

	matched := 0
	bothFailed := 0
	originalOnly := 0
	restoredOnly := 0
	different := 0
	total := 0

	for i, entry := range original {
		if !isImage(entry) {
			continue
		}

		total++

		a := readPage(entry)
		b := readPage(restored[i])

		fmt.Printf("\nPAGE: %s\n", entry.Name)

		fmt.Printf(
			"Original: size=%d hash=%s error=%v\n",
			a.size, a.hash, a.err,
		)

		fmt.Printf(
			"Restored: size=%d hash=%s error=%v\n",
			b.size, b.hash, b.err,
		)

		switch {
		case a.err != nil && b.err != nil:
			bothFailed++

			if a.err.Error() != b.err.Error() ||
				a.size != b.size ||
				a.hash != b.hash {
				different++
				fmt.Println("RESULT: DIFFERENT FAILURE")
			} else {
				fmt.Println("RESULT: IDENTICAL FAILURE")
			}

		case a.err != nil:
			originalOnly++
			fmt.Println("RESULT: ORIGINAL FAILED")

		case b.err != nil:
			restoredOnly++
			fmt.Println("RESULT: RESTORED FAILED")

		case a.hash != b.hash || a.size != b.size:
			different++
			fmt.Println("RESULT: CONTENT MISMATCH")

		default:
			matched++
			fmt.Println("RESULT: MATCH")
		}
	}

	fmt.Println("\n=== CHECKSUM DIAGNOSTIC SUMMARY ===")
	fmt.Printf("Total images: %d\n", total)
	fmt.Printf("Matching images: %d\n", matched)
	fmt.Printf("Both decoders failed: %d\n", bothFailed)
	fmt.Printf("Original-only failures: %d\n", originalOnly)
	fmt.Printf("Restored-only failures: %d\n", restoredOnly)
	fmt.Printf("Different results: %d\n", different)

	if originalOnly != 0 ||
		restoredOnly != 0 ||
		different != 0 {
		os.Exit(2)
	}
}
