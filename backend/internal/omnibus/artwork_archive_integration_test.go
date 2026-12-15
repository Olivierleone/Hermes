package omnibus

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	hermesarchive "hermes/internal/archive"
)

func TestArchiveArtworkIntegration(t *testing.T) {
	if os.Getenv("HERMES_PHASH_VALIDATION") != "1" {
		t.Skip("External artwork fixtures disabled")
	}

	files, err := filepath.Glob(
		"../../../.validation-node/young-avengers-anchor-pages/page-*.jpg",
	)

	if err != nil || len(files) != 42 {
		t.Fatal("Expected 42 cover images", len(files), err)
	}

	sort.Strings(files)

	data, err := os.ReadFile(
		"../../.validation-node/young-avengers-family-issues.json",
	)

	if err != nil {
		t.Fatal(err)
	}

	data = bytes.TrimPrefix(
		data, []byte{0xEF, 0xBB, 0xBF},
	)

	var rawRefs []metronSeriesIssue

	if err := json.Unmarshal(data, &rawRefs); err != nil {
		t.Fatal(err)
	}

	var refs []MetronSeriesReference

	for _, ref := range rawRefs {
		refs = append(refs, MetronSeriesReference{
			MetronID:  ref.ID,
			SeriesID:  ref.Series.ID,
			Series:    ref.Series.Name,
			Number:    ref.Number,
			StartYear: ref.Series.YearBegan,
			RunVolume: ref.Series.Volume,
			CoverHash: ref.CoverHash,
			Source:    "metron",
		})
	}

	archivePath := filepath.Join(
		t.TempDir(), "artwork-integration.cbz",
	)

	output, err := os.Create(archivePath)

	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(output)

	for index, path := range files {
		data, err := os.ReadFile(path)

		if err != nil {
			t.Fatal(err)
		}

		entry, err := writer.Create(
			fmt.Sprintf("%04d.jpg", index+1),
		)

		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := output.Close(); err != nil {
		t.Fatal(err)
	}

	book, err := hermesarchive.Open(archivePath)

	if err != nil {
		t.Fatal(err)
	}

	defer book.Close()

	if book.PageCount() != 42 {
		t.Fatal("Incorrect archive page count")
	}

	t.Log("Real CBZ opened:", book.PageCount(), "pages")

	candidates := make([]Candidate, 42)

	for i := range candidates {
		candidates[i].Page = i + 1
	}

	state, err := NewArtworkRecognitionState(refs)

	if err != nil {
		t.Fatal(err)
	}

	archiveLoader := NewArchiveArtworkLoader(book)

	opened := make(map[int]int)
	interrupt := true

	loader := func(
		ctx context.Context, page int,
	) (image.Image, error) {
		opened[page]++

		return archiveLoader(ctx, page)
	}

	busy := func() bool {
		return interrupt && state.Next >= 10
	}

	started := time.Now()

	err = ScanArtworkRecognition(
		context.Background(),
		state,
		candidates,
		refs,
		loader,
		busy,
		10*time.Second,
	)

	if !errors.Is(err, ErrDeferred) ||
		state.Next != 10 {
		t.Fatal("Incorrect archive interruption", state.Next, err)
	}

	t.Log("Archive processing paused after 10 pages.")

	checkpoint, err := json.Marshal(state)

	if err != nil {
		t.Fatal(err)
	}

	var restored ArtworkRecognitionState

	if err := json.Unmarshal(
		checkpoint, &restored,
	); err != nil {
		t.Fatal(err)
	}

	interrupt = false

	err = ScanArtworkRecognition(
		context.Background(),
		&restored,
		candidates,
		refs,
		loader,
		nil,
		10*time.Second,
	)

	if err != nil {
		t.Fatal(err)
	}

	if restored.Status != "complete" ||
		restored.Next != 42 {
		t.Fatal("Archive processing incomplete")
	}

	accepted := 0

	for _, obs := range restored.Observations {
		if obs.Accepted {
			accepted++
		}

		fmt.Printf(
			"[%02d/42] %s | D=%02d Gap=%02d | Accepted=%t\n",
			obs.Page,
			filepath.Base(files[obs.Page-1]),
			obs.Distance,
			obs.Gap,
			obs.Accepted,
		)
	}

	for page := 1; page <= 42; page++ {
		if opened[page] != 1 {
			t.Fatal("Unexpected page read count", page, opened[page])
		}
	}

	fmt.Println("\n========== ARCHIVE INTEGRATION ==========")

	fmt.Printf("Physical pages processed: %d/42\n", restored.Next)
	fmt.Printf("Accepted artwork matches: %d/42\n", accepted)
	fmt.Printf("Failed pages: %d\n", len(restored.FailedPages))
	fmt.Printf("Saved checkpoint: %d bytes\n", len(checkpoint))
	fmt.Printf("Processing time: %.3fs\n", time.Since(started).Seconds())
	fmt.Println("Duplicate page reads: 0")

	if accepted != 34 {
		t.Error("Artwork acceptance differs from thumbnail baseline")
	}

	if len(restored.FailedPages) != 0 {
		t.Error("Unexpected archive decoding failures")
	}
}
