package offline

import (
	"context"
	"testing"
)

func TestRealityBatchGroupsSameContinuity(t *testing.T) {
	first, _ := automaticPlacementFixture()

	second := first
	second.IssueID = 101
	second.Reference.Number = "142"

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{first, second},
	)

	if err != nil ||
		len(batches) != 1 ||
		len(batches[0].Items) != 2 {
		t.Fatalf("unexpected groups: %+v %v", batches, err)
	}
}

func TestRealityBatchDeduplicatesIssues(t *testing.T) {
	identity, _ := automaticPlacementFixture()

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{
			identity, identity, identity,
		},
	)

	if err != nil ||
		len(batches) != 1 ||
		len(batches[0].Items) != 1 {
		t.Fatalf("duplicates retained: %+v %v", batches, err)
	}
}

func TestRealityBatchMultipleRealities(t *testing.T) {
	identity, reality := automaticPlacementFixture()

	alternate := reality
	alternate.ID = 2
	alternate.Designation = "Earth-811"

	identity.Realities = []Reality{
		reality, alternate,
	}

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil ||
		len(batches) != 2 ||
		batches[0].ContinuityID != "marvel-earth-616" ||
		batches[1].ContinuityID != "marvel-earth-811" {
		t.Fatalf("unexpected reality groups: %+v %v",
			batches, err)
	}
}

func TestRealityBatchUnresolvedExcluded(t *testing.T) {
	identity, _ := automaticPlacementFixture()
	identity.Status = "ambiguous"

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil || len(batches) != 0 {
		t.Fatal("ambiguous identity accepted")
	}
}

func TestRealityBatchUnsupportedRealityExcluded(t *testing.T) {
	identity, reality := automaticPlacementFixture()

	reality.Franchise = "dc"
	identity.Realities = []Reality{reality}

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil || len(batches) != 0 {
		t.Fatal("unsupported continuity accepted")
	}
}

func TestRealityBatchNoInventedDates(t *testing.T) {
	identity, _ := automaticPlacementFixture()

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil || len(batches) != 1 ||
		len(batches[0].Items) != 1 {
		t.Fatal("missing placement batch")
	}

	item := batches[0].Items[0]

	if item.FictionalStartYear != nil ||
		item.FictionalEndYear != nil ||
		item.RelativeOrder != nil ||
		item.Precision != "unknown" {
		t.Fatal("unsupported fictional chronology generated")
	}
}

func TestRealityBatchIdentityLimit(t *testing.T) {
	identities := make(
		[]RealityIdentityResult, 2001,
	)

	_, err := PrepareRealityPlacementBatches(
		identities,
	)

	if err == nil {
		t.Fatal("oversized batch accepted")
	}
}

func TestRealityBatchExistingPlacementSkipped(t *testing.T) {
	db := automaticPlacementDatabase(t)
	identity, _ := automaticPlacementFixture()

	_, err := db.Exec(`
INSERT INTO chronology_placements
VALUES (
    'marvel-earth-616',
    'The X-Men',
    '141',
    'Marvel',
    'issue',
    1963,
    1981
)
`)

	if err != nil {
		t.Fatal(err)
	}

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := ImportRealityPlacementBatches(
		context.Background(),
		db,
		"fixture",
		batches,
	)

	if err != nil ||
		result.Existing != 1 ||
		result.Added != 0 {
		t.Fatalf("existing placement duplicated: %+v %v",
			result, err)
	}
}

func TestRealityBatchCancellation(t *testing.T) {
	db := automaticPlacementDatabase(t)
	identity, _ := automaticPlacementFixture()

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err = ImportRealityPlacementBatches(
		ctx, db, "fixture", batches,
	)

	if err == nil {
		t.Fatal("cancelled import continued")
	}
}

func TestRealityBatchRejectsFictionalDate(t *testing.T) {
	db := automaticPlacementDatabase(t)
	identity, _ := automaticPlacementFixture()

	batches, err := PrepareRealityPlacementBatches(
		[]RealityIdentityResult{identity},
	)

	if err != nil || len(batches) != 1 {
		t.Fatal("missing batch")
	}

	year := 1981
	batches[0].Items[0].FictionalStartYear = &year

	_, err = ImportRealityPlacementBatches(
		context.Background(),
		db,
		"fixture",
		batches,
	)

	if err == nil {
		t.Fatal("invented fictional date accepted")
	}
}
