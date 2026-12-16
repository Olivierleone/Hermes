package omnibus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestCollectionGapLiveFixture(t *testing.T) {
	if os.Getenv("HERMES_PHASH_VALIDATION") != "1" {
		t.Skip("External fixture disabled")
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

	var refs []IssueReference
	var fusion []ArtworkFusionResult

	load(
		"../../.validation-node/phase7-ordered-collection.json",
		&refs,
	)

	load(
		"../../.validation-node/native-artwork-ocr-fusion.json",
		&fusion,
	)

	if len(refs) != 42 || len(fusion) != 204 {
		t.Fatal("Unexpected validation fixture counts")
	}

	var anchors []CollectionAnchor

	for _, row := range fusion {
		if row.Status != "agreement" &&
			row.Status != "artwork_only" &&
			row.Status != "ocr_only" {
			continue
		}

		id := fmt.Sprintf("metron:%d", row.MetronID)

		var matches []IssueReference

		for _, ref := range refs {
			if (ref.ID == id || (row.Status == "ocr_only" && row.MetronID == 0)) &&
				normalizeRecognitionText(ref.Series) ==
					normalizeRecognitionText(row.Series) &&
				numberedReferenceNumber(ref.Number) ==
					numberedReferenceNumber(row.Number) {
				matches = append(matches, ref)
			}
		}

		if len(matches) != 1 {
			t.Fatalf(
				"Unmapped identity: page %d %s #%s ID=%s",
				row.Page, row.Series, row.Number, id,
			)
		}

		anchors = append(anchors, CollectionAnchor{
			IssueID:    matches[0].ID,
			Page:       row.Page,
			Confidence: .90,
		})
	}

	gaps := PlanCollectionGaps(anchors, refs)

	fmt.Println("\n========== NATIVE GAP PREDICTIONS ==========")
	fmt.Printf("References: %d\n", len(refs))
	fmt.Printf("Recognized anchors: %d\n", len(anchors))
	fmt.Printf("Planned gaps: %d\n", len(gaps))

	for _, gap := range gaps {
		fmt.Printf(
			"Position %d | %s #%s | Predicted page %d\n",
			gap.Reference.Position,
			gap.Reference.Series,
			gap.Reference.Number,
			gap.PredictedPage,
		)

		fmt.Printf(
			"  Search order: %v\n",
			CollectionGapSearchOrder(
				gap, NumberedRecoverySearchLimit,
			),
		)
	}

	// Evaluation labels are loaded only after planning.
	var expected []struct {
		IssueID string `json:"issueId"`
		Page    int    `json:"page"`
	}

	load(
		"../../.validation-node/phase7-expected-anchors.json",
		&expected,
	)

	if len(expected) != 42 {
		t.Fatal("Unexpected evaluation label count")
	}

	expectedByID := make(map[string]int)
	recognized := make(map[string]bool)

	for _, item := range expected {
		expectedByID[item.IssueID] = item.Page
	}

	correct := 0
	incorrect := 0

	for _, anchor := range anchors {
		if expectedByID[anchor.IssueID] == anchor.Page {
			correct++
			recognized[anchor.IssueID] = true
		} else {
			incorrect++

			fmt.Printf(
				"INCORRECT: %s page %d expected %d\n",
				anchor.IssueID,
				anchor.Page,
				expectedByID[anchor.IssueID],
			)
		}
	}

	fmt.Println("\n========== BASELINE IDENTITY ACCURACY ==========")
	fmt.Printf("Correct identities: %d/42\n", correct)
	fmt.Printf("Incorrect identities: %d\n", incorrect)

	covered := 0
	totalChecks := 0
	maximumChecks := 0
	coveredIDs := make(map[string]bool)

	fmt.Println("\n========== GAP LOCATION VALIDATION ==========")

	for _, gap := range gaps {
		actual, exists := expectedByID[gap.Reference.ID]

		if !exists || recognized[gap.Reference.ID] {
			t.Fatal("Unexpected recovery identity")
		}

		order := CollectionGapSearchOrder(
			gap, NumberedRecoverySearchLimit,
		)

		maximumChecks += len(order)
		checks := 0

		for i, page := range order {
			if page == actual {
				checks = i + 1
				break
			}
		}

		if checks > 0 {
			covered++
			totalChecks += checks
			coveredIDs[gap.Reference.ID] = true
		}

		fmt.Printf(
			"%s #%s | Predicted=%d Actual=%d Checks=%d Covered=%t\n",
			gap.Reference.Series,
			gap.Reference.Number,
			gap.PredictedPage,
			actual,
			checks,
			checks > 0,
		)
	}

	missing := len(expected) - len(recognized)

	fmt.Println("\n========== FINAL RESULTS ==========")
	fmt.Printf("Correct baseline identities: %d/42\n", correct)
	fmt.Printf("Missing identities: %d\n", missing)
	fmt.Printf("Missing locations covered: %d/%d\n",
		len(coveredIDs), missing)
	fmt.Printf("Checks to reach labelled covers: %d\n", totalChecks)
	fmt.Printf("Maximum planned checks: %d\n", maximumChecks)

	fmt.Println("Location predictions only; identities not recovered.")

	if incorrect != 0 ||
		correct != 36 ||
		covered != 6 ||
		len(coveredIDs) != 6 ||
		len(gaps) != 6 {
		t.Fatal("Collection gap validation failed")
	}
}
