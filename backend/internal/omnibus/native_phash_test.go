package omnibus

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativePHashCompatibility(t *testing.T) {
	if os.Getenv("HERMES_PHASH_VALIDATION") != "1" {
		t.Skip("External hash fixtures disabled")
	}

	root := "../../../.validation-node/young-avengers-anchor-pages"

	data, err := os.ReadFile(
		"../../.validation-node/phash-reference-fixtures.json",
	)

	if err != nil {
		t.Fatal(err)
	}

	var fixtures []struct {
		File string `json:"file"`
		Hash string `json:"hash"`
	}

	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}

	if len(fixtures) == 0 {
		t.Fatal("No hash fixtures")
	}

	exact := 0
	withinTwo := 0
	totalDistance := 0
	maxDistance := 0

	started := time.Now()

	for _, fixture := range fixtures {
		file, err := os.Open(
			filepath.Join(root, fixture.File),
		)

		if err != nil {
			t.Fatal(err)
		}

		img, _, err := image.Decode(file)
		file.Close()

		if err != nil {
			t.Fatal(err)
		}

		hash, err := NativePerceptualHash(img)

		if err != nil {
			t.Fatal(err)
		}

		distance, err := CoverHashDistance(
			hash, fixture.Hash,
		)

		if err != nil {
			t.Fatal(err)
		}

		if distance == 0 {
			exact++
		}

		if distance <= 2 {
			withinTwo++
		}

		totalDistance += distance
		maxDistance = max(maxDistance, distance)

		fmt.Printf(
			"%s | Go: %s | Python: %s | Distance: %d\n",
			fixture.File, hash, fixture.Hash, distance,
		)
	}

	fmt.Println("\n========== COMPATIBILITY ==========")

	fmt.Printf("Exact matches: %d/%d\n",
		exact, len(fixtures))

	fmt.Printf("Within 2 bits: %d/%d\n",
		withinTwo, len(fixtures))

	fmt.Printf("Mean bit distance: %.3f\n",
		float64(totalDistance)/float64(len(fixtures)))

	fmt.Printf("Maximum bit distance: %d\n",
		maxDistance)

	fmt.Printf("Total Go processing: %.3fs\n",
		time.Since(started).Seconds())

	if exact != len(fixtures) {
		t.Error("Exact ImageHash compatibility not established")
	}
}
