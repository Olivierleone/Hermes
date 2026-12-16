package omnibus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCollectionArtworkIntegratedFixture(t *testing.T) {
	if os.Getenv("HERMES_COLLECTION_VALIDATION") != "1" {
		t.Skip("External collection fixture disabled")
	}

	root := "../../.validation-node"

	load := func(name string, target any) {
		t.Helper()

		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}

		data = bytes.TrimPrefix(
			data, []byte{0xef, 0xbb, 0xbf},
		)

		if err := json.Unmarshal(data, target); err != nil {
			t.Fatal(err)
		}
	}

	var catalog []IssueReference
	var fusion []ArtworkFusionResult

	load("phase7-ordered-collection.json", &catalog)
	load("phase7-compatible-fusion.json", &fusion)

	var expected []struct {
		IssueID string `json:"issueId"`
		Page    int    `json:"page"`
	}

	load("phase7-expected-anchors.json", &expected)

	var refs []MetronSeriesReference
	expectedByID := make(map[int]int)

	for _, item := range catalog {
		id, err := strconv.Atoi(
			strings.TrimPrefix(item.ID, "metron:"),
		)

		if err != nil ||
			item.StartYear == nil ||
			item.RunVolume == nil {
			t.Fatal("Incomplete reference", item.ID)
		}

		refs = append(refs, MetronSeriesReference{
			MetronID:  id,
			Series:    item.Series,
			Number:    item.Number,
			StartYear: *item.StartYear,
			RunVolume: *item.RunVolume,
			CoverHash: item.CoverHash,
			Source:    "metron",
		})
	}

	for _, row := range expected {
		id, err := strconv.Atoi(
			strings.TrimPrefix(row.IssueID, "metron:"),
		)

		if err != nil {
			t.Fatal(err)
		}

		expectedByID[id] = row.Page
	}

	fmt.Println("\n========== DYNAMIC RECOVERY PLANNING ==========")

	tasks := PlanCollectionArtworkTasks(
		catalog, refs, fusion,
	)

	fmt.Printf("Catalog references: %d\n", len(catalog))
	fmt.Printf("Artwork references: %d\n", len(refs))
	fmt.Printf("Fusion observations: %d\n", len(fusion))
	fmt.Printf("Dynamically generated tasks: %d\n", len(tasks))

	if len(tasks) == 0 {
		t.Fatal("No eligible recovery tasks")
	}

	for _, task := range tasks {
		fmt.Printf(
			"ID %d | Position %d | Predicted %d | Window %v\n",
			task.MetronID,
			task.Gap.Issue,
			task.Gap.PredictedPage,
			NumberedGapSearchOrder(
				task.Gap, CollectionArtworkSearchLimit,
			),
		)
	}

	if err := ValidateCollectionArtworkPageCount(
		tasks, 1018,
	); err != nil {
		t.Fatal(err)
	}

	fingerprint, err := CollectionArtworkFingerprint(
		"f62244f963a1bf2ad2b44baeb9d11992a210b0b775602b253b2394b649924de2",
		refs, catalog, tasks,
	)

	if err != nil {
		t.Fatal(err)
	}

	state, err := NewCollectionArtworkState(
		fingerprint, tasks,
	)

	if err != nil {
		t.Fatal(err)
	}

	calls := 0
	busy := false

	loader := ArtworkPageLoader(
		func(ctx context.Context, page int) (image.Image, error) {
			file, err := os.Open(filepath.Join(
				root,
				"phase7-highres-pages",
				fmt.Sprintf("page-%04d.png", page),
			))

			if err != nil {
				return nil, err
			}

			defer file.Close()

			img, _, err := image.Decode(file)

			if err == nil {
				calls++
			}

			// Simulate a reader opening a book after three pages.
			if calls == 3 {
				busy = true
			}

			return img, err
		},
	)

	fmt.Println("\n========== PAUSE AND RESTORE ==========")

	started := time.Now()

	err = ScanCollectionArtwork(
		context.Background(),
		state, fingerprint, tasks, refs,
		loader,
		func() bool { return busy },
		30*time.Second,
	)

	if !errors.Is(err, ErrDeferred) ||
		calls != 3 {
		t.Fatalf("Unexpected pause: calls=%d err=%v", calls, err)
	}

	fmt.Printf("Paused after %d page comparisons\n", calls)

	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}

	var restored CollectionArtworkState

	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}

	if err := restored.Validate(
		fingerprint, tasks,
	); err != nil {
		t.Fatal(err)
	}

	fmt.Printf("Checkpoint serialized: %d bytes\n", len(encoded))
	fmt.Println("Checkpoint restored and validated.")

	busy = false

	fmt.Println("\n========== RESUMED CONTROLLER ==========")

	slices := 0

	for !restored.Complete() {
		slices++

		if slices > 100 {
			t.Fatal("Recovery exceeded scheduler slice limit")
		}

		err := ScanCollectionArtwork(
			context.Background(),
			&restored,
			fingerprint,
			tasks,
			refs,
			loader,
			func() bool { return busy },
			2*time.Second,
		)

		if err != nil && !errors.Is(err, ErrDeferred) {
			t.Fatal(err)
		}

		fmt.Printf(
			"Slice %d | Completed windows %d/%d | Reads %d\n",
			slices, restored.Next, len(tasks), calls,
		)
	}

	results := CollectionArtworkReviewResults(&restored)

	correct := 0
	incorrect := 0
	unresolved := 0
	expectedChecks := 0

	fmt.Println("\n========== INTEGRATED RESULTS ==========")

	for _, task := range tasks {
		expectedChecks += len(NumberedGapSearchOrder(
			task.Gap, CollectionArtworkSearchLimit,
		))
	}

	for _, result := range results {
		actual := expectedByID[result.MetronID]

		fmt.Printf(
			"ID %d | Suggested=%d | Actual=%d | D=%d | Margin=%d | %s\n",
			result.MetronID,
			result.Page,
			actual,
			result.Distance,
			result.WindowGap,
			result.Status,
		)

		switch {
		case result.Page == 0:
			unresolved++

		case result.Status != "review_required":
			t.Fatal("Recovery escaped review-only mode")

		case result.Page == actual:
			correct++

		default:
			incorrect++
		}
	}

	fmt.Println("\n========== FINAL CONTROLLER SUMMARY ==========")
	fmt.Printf("Dynamic tasks: %d\n", len(tasks))
	fmt.Printf("Correct review proposals: %d\n", correct)
	fmt.Printf("Incorrect review proposals: %d\n", incorrect)
	fmt.Printf("Unresolved: %d\n", unresolved)
	fmt.Printf("Page reads: %d/%d\n", calls, expectedChecks)
	fmt.Printf("Resumed slices: %d\n", slices)
	fmt.Printf("Elapsed: %.3fs\n", time.Since(started).Seconds())
	fmt.Println("No automatic identity verification.")

	if calls != expectedChecks {
		t.Fatal("Duplicate or missing processing")
	}

	if incorrect != 0 {
		t.Fatal("Incorrect recovery proposals")
	}

	if correct == 0 {
		t.Fatal("No successful review proposals")
	}
}
