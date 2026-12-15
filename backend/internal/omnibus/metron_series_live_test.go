package omnibus

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestMetronSeriesLive(t *testing.T) {
	if os.Getenv("HERMES_LIVE_METRON_TEST") != "1" {
		t.Skip("Live Metron test disabled")
	}

	config := LoadMetronConfig()

	provider, err := NewMetronHashProvider(config)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	started := time.Now()

	refs, err := provider.ListSeriesReferences(ctx, 5537)
	if err != nil {
		t.Fatal(err)
	}

	hashes := 0
	metadata := 0
	mapped := 0

	numbers := make(map[string]bool)

	for _, ref := range refs {
		if ref.CoverHash != "" {
			hashes++
		}

		if ref.StartYear > 0 && ref.RunVolume > 0 {
			metadata++
		}

		if ref.CanonicalID != "" {
			mapped++
		}

		numbers[ref.Number] = true
	}

	if len(refs) == 0 {
		t.Fatal("No series references returned")
	}

	t.Logf("Series: %s", refs[0].Series)
	t.Logf("Metron series ID: %d", refs[0].SeriesID)
	t.Logf("Start year: %d", refs[0].StartYear)
	t.Logf("Volume: %d", refs[0].RunVolume)
	t.Logf("Total series references: %d", len(refs))
	t.Logf("Unique issue numbers: %d", len(numbers))
	t.Logf("Available cover hashes: %d", hashes)
	t.Logf("Complete run metadata: %d", metadata)
	t.Logf("Existing canonical mappings: %d", mapped)
	t.Logf("External-only references: %d", len(refs)-mapped)
	t.Logf("Fractional issue available: %t", numbers["1/2"])
	t.Logf("Request duration: %.3fs", time.Since(started).Seconds())

	missing := 0

	for _, number := range []string{
		"1", "9", "15", "28", "39", "1/2",
	} {
		if !numbers[number] {
			t.Errorf("Expected issue #%s missing", number)
			missing++
		}
	}

	if missing == 0 {
		t.Log("Expected sample issue numbers available.")
	}

	if hashes == 0 {
		t.Fatal("No usable cover hashes returned")
	}
}
