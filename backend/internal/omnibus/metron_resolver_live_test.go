package omnibus

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMetronAutomaticResolutionLive(t *testing.T) {
	if os.Getenv("HERMES_LIVE_METRON_TEST") != "1" {
		t.Skip("Live Metron validation disabled")
	}

	data, err := os.ReadFile(
		"../../.validation-node/ultimate-spiderman-issues.json",
	)

	if err != nil {
		t.Fatal(err)
	}

	data = bytes.TrimPrefix(
		data, []byte{0xEF, 0xBB, 0xBF},
	)

	var expected []metronSeriesIssue

	if err := json.Unmarshal(data, &expected); err != nil {
		t.Fatal(err)
	}

	if len(expected) != 40 {
		t.Fatal("Unexpected reference count", len(expected))
	}

	config := LoadMetronConfig()
	config.Enabled = true

	provider, err := NewMetronHashProvider(config)

	if err != nil {
		t.Fatal("Metron provider unavailable; check configuration")
	}

	var contents []IssueReference

	expectedByNumber := make(map[string]metronSeriesIssue)

	for _, ref := range expected {
		year := ref.Series.YearBegan
		volume := ref.Series.Volume

		number := numberedReferenceNumber(ref.Number)

		contents = append(contents, IssueReference{
			Series:     ref.Series.Name,
			Number:     number,
			StartYear:  &year,
			RunVolume:  &volume,
			NumberKind: "issue",
		})

		expectedByNumber[number] = ref
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 90*time.Second,
	)

	defer cancel()

	started := time.Now()

	resolved, err := provider.ResolveCollectionArtwork(
		ctx, contents,
	)

	if err != nil {
		t.Fatal("Automatic Metron resolution failed:", err)
	}

	matchedIDs := 0
	matchedHashes := 0

	seriesIDs := make(map[int]bool)
	seen := make(map[string]bool)

	for _, ref := range resolved {
		number := numberedReferenceNumber(ref.Number)

		original, ok := expectedByNumber[number]

		if !ok || seen[number] {
			t.Fatal("Unexpected or duplicate resolved issue", number)
		}

		seen[number] = true
		seriesIDs[ref.SeriesID] = true

		sameID := ref.MetronID == original.ID
		sameHash := ref.CoverHash == original.CoverHash

		if sameID {
			matchedIDs++
		}

		if sameHash {
			matchedHashes++
		}

		if ref.CanonicalID != "" {
			t.Fatal("Unexpected canonical identity assignment")
		}

		fmt.Printf(
			"%s #%s | Series ID: %d | Issue ID: %d | Identity match: %t | Hash match: %t\n",
			ref.Series,
			ref.Number,
			ref.SeriesID,
			ref.MetronID,
			sameID,
			sameHash,
		)
	}

	fmt.Println("\n========== LIVE AUTOMATIC RESOLUTION ==========")

	fmt.Printf("Expected references: %d\n", len(expected))
	fmt.Printf("Resolved references: %d\n", len(resolved))
	fmt.Printf("Discovered series: %d\n", len(seriesIDs))
	fmt.Printf("Matching issue identities: %d/40\n", matchedIDs)
	fmt.Printf("Matching cover hashes: %d/40\n", matchedHashes)
	fmt.Printf("Resolution time: %.3fs\n", time.Since(started).Seconds())

	if len(resolved) != 40 ||
		matchedIDs != 40 ||
		matchedHashes != 40 ||
		len(seriesIDs) != 1 {
		t.Fatal("Automatic resolution differs from existing references")
	}

	encoded, err := json.MarshalIndent(
		resolved, "", "  ",
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		"../../.validation-node/metron-automatic-resolution.json",
		encoded,
		0600,
	); err != nil {
		t.Fatal(err)
	}

	t.Log("LIVE AUTOMATIC METRON RESOLUTION PASSED")
}
