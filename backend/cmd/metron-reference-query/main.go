// Command metron-reference-query resolves a caller-supplied, independently
// generated ImageHash manifest through Metron. It never reads credentials from
// arguments, prints them, downloads artwork or writes Hermes databases.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"hermes/internal/omnibus"
)

type hashInput struct {
	Page      int    `json:"page"`
	CoverHash string `json:"coverHash"`
}

type hashResult struct {
	Page       int                          `json:"page"`
	CoverHash  string                       `json:"coverHash"`
	DurationMS int64                        `json:"durationMs"`
	References []omnibus.CoverHashReference `json:"references,omitempty"`
	Error      string                       `json:"error,omitempty"`
}

func main() {
	hashesPath := flag.String("hashes", "", "JSON file containing page/coverHash entries")
	mapPath := flag.String("gcd-map", "", "JSON object mapping Metron gcd_id to existing Hermes canonical issue ID")
	outputPath := flag.String("out", "", "optional JSON output path; stdout when empty")
	distance := flag.Int("max-distance", 10, "Metron candidate distance (0..20)")
	validateOnly := flag.Bool("validate-only", false, "validate local manifests without constructing a provider or making requests")
	flag.Parse()
	if strings.TrimSpace(*hashesPath) == "" || strings.TrimSpace(*mapPath) == "" {
		log.Fatal("usage: metron-reference-query -hashes <hashes.json> -gcd-map <gcd-map.json> [-max-distance 10] [-out report.json]")
	}
	if *distance < 0 || *distance > 20 {
		log.Fatal("max-distance must be between 0 and 20")
	}
	var inputs []hashInput
	if err := readJSON(*hashesPath, &inputs); err != nil {
		log.Fatal(err)
	}
	var gcdMap map[string]string
	if err := readJSON(*mapPath, &gcdMap); err != nil {
		log.Fatal(err)
	}
	if err := validateInputs(inputs, gcdMap); err != nil {
		log.Fatal(err)
	}
	if *validateOnly {
		fmt.Printf("validated %d hash entries and %d GCD mappings\n", len(inputs), len(gcdMap))
		return
	}
	config := omnibus.LoadMetronConfig()
	config.ResolveGCDIdentity = func(gcdID string) (string, bool) {
		canonicalID, ok := gcdMap[gcdID]
		return strings.TrimSpace(canonicalID), ok && strings.TrimSpace(canonicalID) != ""
	}
	provider, err := omnibus.NewMetronHashProvider(config)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	results := make([]hashResult, 0, len(inputs))
	for _, input := range inputs {
		started := time.Now()
		item := hashResult{Page: input.Page, CoverHash: input.CoverHash}
		references, queryErr := provider.SearchByCoverHash(ctx, input.CoverHash, *distance)
		item.DurationMS = time.Since(started).Milliseconds()
		if queryErr != nil {
			item.Error = queryErr.Error()
		} else {
			item.References = references
		}
		results = append(results, item)
	}
	encoded, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if *outputPath != "" {
		if err := os.WriteFile(*outputPath, encoded, 0600); err != nil {
			log.Fatal(err)
		}
		return
	}
	fmt.Println(string(encoded))
}

func validateInputs(inputs []hashInput, gcdMap map[string]string) error {
	seenPages := make(map[int]bool, len(inputs))
	for _, input := range inputs {
		if input.Page < 1 || seenPages[input.Page] {
			return fmt.Errorf("invalid or duplicate hash page %d", input.Page)
		}
		seenPages[input.Page] = true
		if _, err := omnibus.NormalizeCoverHash(input.CoverHash); err != nil {
			return fmt.Errorf("page %d has invalid coverHash", input.Page)
		}
	}
	for gcdID, canonicalID := range gcdMap {
		if strings.TrimSpace(gcdID) == "" || strings.TrimSpace(canonicalID) == "" {
			return fmt.Errorf("GCD map contains an empty key or canonical ID")
		}
	}
	return nil
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
