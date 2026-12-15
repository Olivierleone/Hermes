package omnibus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestNativeArtworkMatchingParity(t *testing.T) {
	if os.Getenv("HERMES_PHASH_VALIDATION") != "1" {
		t.Skip("External fixtures disabled")
	}

	root := "../../../.validation-node/young-avengers-anchor-pages"

	var fixtures []struct {
		File   string   `json:"file"`
		Hashes []string `json:"hashes"`
	}

	var refs []struct {
		ID        int    `json:"id"`
		Issue     string `json:"issue"`
		CoverHash string `json:"cover_hash"`
	}

	load := func(path string, target any) {
		t.Helper()

		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		data = bytes.TrimPrefix(
			data, []byte{0xEF, 0xBB, 0xBF},
		)

		if err := json.Unmarshal(data, target); err != nil {
			t.Fatal(err)
		}
	}

	load(
		"../../.validation-node/adaptive-phash-fixtures.json",
		&fixtures,
	)

	load(
		"../../.validation-node/young-avengers-family-issues.json",
		&refs,
	)

	if len(fixtures) != 42 || len(refs) != 42 {
		t.Fatal("Unexpected validation fixture count")
	}

	type match struct {
		ID       int
		Issue    string
		Distance int
	}

	rank := func(hashes []string) []match {
		var matches []match

		for _, ref := range refs {

			distance := 65

			for _, hash := range hashes {
				d, err := CoverHashDistance(hash, ref.CoverHash)

				if err == nil && d < distance {
					distance = d
				}
			}

			if distance == 65 {
				continue
			}

			matches = append(matches, match{
				ID:       ref.ID,
				Issue:    ref.Issue,
				Distance: distance,
			})
		}

		sort.Slice(matches, func(i, j int) bool {
			if matches[i].Distance != matches[j].Distance {
				return matches[i].Distance < matches[j].Distance
			}

			return matches[i].ID < matches[j].ID
		})

		return matches
	}

	accepted := func(matches []match) bool {
		return len(matches) >= 2 &&
			matches[0].Distance <= 10 &&
			matches[1].Distance-matches[0].Distance >= 8
	}

	sameIdentity := 0
	sameDecision := 0
	goAccepted := 0
	pythonAccepted := 0
	unsafeChanges := 0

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

		hashes, err := NativeArtworkHashes(img)
		if err != nil {
			t.Fatal(err)
		}

		native := rank(hashes)
		python := rank(fixture.Hashes)

		if len(native) < 2 || len(python) < 2 {
			t.Fatal("Insufficient reference hashes")
		}

		goOK := accepted(native)
		pythonOK := accepted(python)

		if native[0].ID == python[0].ID {
			sameIdentity++
		}

		if goOK == pythonOK {
			sameDecision++
		}

		if goOK {
			goAccepted++
		}

		if pythonOK {
			pythonAccepted++
		}

		if goOK && (!pythonOK ||
			native[0].ID != python[0].ID) {
			unsafeChanges++
		}

		fmt.Printf(
			"%s | Go: D=%02d Gap=%02d | Python: D=%02d Gap=%02d | Same ID: %t | Go accepted: %t | Python accepted: %t\n",
			fixture.File,
			native[0].Distance,
			native[1].Distance-native[0].Distance,
			python[0].Distance,
			python[1].Distance-python[0].Distance,
			native[0].ID == python[0].ID,
			goOK,
			pythonOK,
		)
	}

	fmt.Println("\n========== MATCHING PARITY ==========")

	fmt.Printf("Same nearest identity: %d/%d\n",
		sameIdentity, len(fixtures))

	fmt.Printf("Same acceptance decision: %d/%d\n",
		sameDecision, len(fixtures))

	fmt.Printf("Native Go accepted: %d\n", goAccepted)
	fmt.Printf("Python accepted: %d\n", pythonAccepted)

	fmt.Printf("New or changed accepted matches: %d\n",
		unsafeChanges)

	fmt.Printf("Total processing: %.3fs\n",
		time.Since(started).Seconds())

	if unsafeChanges != 0 || sameDecision != len(fixtures) {
		t.Error("Full matching parity not established")
	}
}
