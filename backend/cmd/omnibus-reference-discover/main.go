// Command omnibus-reference-discover builds a review-only local reference
// manifest from independently verified standalone CBZ/CBR files. It reads
// only the selected cover page and never changes an archive or database.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"hermes/internal/archive"
	"hermes/internal/omnibus"
	"hermes/internal/scanner"
)

const maxManifestBytes = 4 << 20

type verifiedEntry struct {
	SourceBookID     string `json:"sourceBookId"`
	CanonicalIssueID string `json:"canonicalIssueId"`
	VariantOfID      string `json:"variantOfId,omitempty"`
	ArchiveSHA256    string `json:"archiveSha256,omitempty"`
	SourcePage       int    `json:"sourcePage,omitempty"`
	Verified         bool   `json:"verified"`
}

type report struct {
	Root                string                        `json:"root"`
	TargetArchiveSHA256 string                        `json:"targetArchiveSha256,omitempty"`
	DiscoveredArchives  int                           `json:"discoveredArchives"`
	SkippedUnverified   int                           `json:"skippedUnverified"`
	SkippedTarget       int                           `json:"skippedTarget"`
	DecodeFailures      int                           `json:"decodeFailures"`
	References          []omnibus.LocalCoverReference `json:"references"`
}

func main() {
	root := flag.String("root", "", "local standalone CBZ/CBR root (read-only)")
	manifestPath := flag.String("verified-manifest", "", "JSON manifest of existing verified canonical identities")
	targetPath := flag.String("target", "", "target omnibus to exclude (optional local path)")
	outputPath := flag.String("output", "", "optional JSON output path; stdout when empty")
	flag.Parse()
	if strings.TrimSpace(*root) == "" || strings.TrimSpace(*manifestPath) == "" {
		fmt.Fprintln(os.Stderr, "usage: omnibus-reference-discover -root <standalone-root> -verified-manifest <manifest.json> [-target <omnibus.cbr>] [-output <report.json>")
		os.Exit(2)
	}
	books, err := scanner.Scan(*root)
	if err != nil {
		fatal(err)
	}
	manifest, err := readManifest(*manifestPath)
	if err != nil {
		fatal(err)
	}
	byBookID := make(map[string]verifiedEntry, len(manifest))
	for _, entry := range manifest {
		if entry.SourceBookID != "" {
			byBookID[entry.SourceBookID] = entry
		}
	}
	targetID, targetHash := targetIdentity(books, *targetPath)
	result := report{Root: filepath.Base(filepath.Clean(*root)), TargetArchiveSHA256: targetHash, DiscoveredArchives: len(books), References: make([]omnibus.LocalCoverReference, 0)}
	for _, book := range books {
		if book.Format != "cbz" && book.Format != "cbr" {
			continue
		}
		entry, ok := byBookID[book.ID]
		if !ok || !entry.Verified || entry.CanonicalIssueID == "" {
			result.SkippedUnverified++
			continue
		}
		if book.ID == targetID || (targetHash != "" && strings.EqualFold(entry.ArchiveSHA256, targetHash)) {
			result.SkippedTarget++
			continue
		}
		page := entry.SourcePage
		if page < 1 {
			page = 1
		}
		opened, err := archive.Open(book.Path)
		if err != nil {
			result.DecodeFailures++
			continue
		}
		if page > opened.PageCount() {
			_ = opened.Close()
			result.DecodeFailures++
			continue
		}
		stream, err := opened.OpenPage(page - 1)
		if err != nil {
			_ = opened.Close()
			result.DecodeFailures++
			continue
		}
		img, _, decodeErr := image.Decode(stream)
		_ = stream.Close()
		_ = opened.Close()
		if decodeErr != nil {
			result.DecodeFailures++
			continue
		}
		result.References = append(result.References, omnibus.LocalCoverReference{
			CanonicalIssueID: entry.CanonicalIssueID,
			VariantOfID:      entry.VariantOfID,
			SourceBookID:     book.ID,
			ArchiveSHA256:    entry.ArchiveSHA256,
			SourcePage:       page,
			Fingerprint:      omnibus.BuildReferenceCoverFingerprint(img),
			Source:           "local-standalone",
			Verified:         true,
		})
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fatal(err)
	}
	if *outputPath != "" {
		if err := os.WriteFile(*outputPath, encoded, 0600); err != nil {
			fatal(err)
		}
		return
	}
	fmt.Println(string(encoded))
}

func readManifest(path string) ([]verifiedEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxManifestBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxManifestBytes {
		return nil, fmt.Errorf("verified manifest exceeds %d bytes", maxManifestBytes)
	}
	var entries []verifiedEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func targetIdentity(books []scanner.Book, path string) (string, string) {
	if strings.TrimSpace(path) == "" {
		return "", ""
	}
	target, err := filepath.Abs(path)
	if err != nil {
		return "", ""
	}
	targetHash := hashFile(target)
	for _, book := range books {
		candidate, err := filepath.Abs(book.Path)
		if err == nil && strings.EqualFold(candidate, target) {
			return book.ID, targetHash
		}
	}
	return "", targetHash
}

func hashFile(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return ""
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
