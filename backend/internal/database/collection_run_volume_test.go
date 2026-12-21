package database

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

func TestResolveCollectionRunVolume(t *testing.T) {
	type candidate struct {
		publisher string
		year      int
		volume    any
	}

	cases := []struct {
		name       string
		candidates []candidate
		expected   int
	}{
		{
			"UniqueMatch",
			[]candidate{{"Marvel", 2000, 1}},
			1,
		},
		{
			"ConsistentDuplicates",
			[]candidate{
				{"Marvel", 2000, 1},
				{"Marvel", 2000, 1},
			},
			1,
		},
		{
			"ConflictingVolumes",
			[]candidate{
				{"Marvel", 2000, 1},
				{"Marvel", 2000, 2},
			},
			0,
		},
		{
			"DifferentPublisher",
			[]candidate{{"Other Publisher", 2000, 1}},
			0,
		},
		{
			"DifferentRun",
			[]candidate{{"Marvel", 2024, 2}},
			0,
		},
		{
			"SeparateRunsPreserved",
			[]candidate{
				{"Marvel", 2000, 1},
				{"Marvel", 2024, 2},
			},
			1,
		},
		{
			"MissingVolume",
			[]candidate{{"Marvel", 2000, nil}},
			0,
		},
		{
			"NoCatalogEvidence",
			nil,
			0,
		},
		{
			"InvalidVolume",
			[]candidate{{"Marvel", 2000, -1}},
			0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := Open(filepath.Join(t.TempDir(), "catalog.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			year := 2000

			ref := ComicReference{
				Series:     "Example Spider-Man",
				Number:     "1",
				NumberKind: "issue",
				Publisher:  "Marvel",
				StartYear:  &year,
			}

			for i, row := range tc.candidates {
				_, err := db.Exec(`
INSERT INTO catalog_comics (
    identity_hash,
    series_name,
    issue_number,
    number_kind,
    publisher,
    series_start_year,
    run_volume,
    match_key,
    reference_json
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
					fmt.Sprintf("fixture-%d", i),
					ref.Series,
					ref.Number,
					ref.NumberKind,
					row.publisher,
					row.year,
					row.volume,
					chronologyCandidateKey(ref.Series, ref.Number),
					"{}",
				)

				if err != nil {
					t.Fatal(err)
				}
			}

			actual, err := ResolveCollectionRunVolume(
				context.Background(), db, ref,
			)

			if err != nil {
				t.Fatal(err)
			}

			if tc.expected == 0 {
				if actual != nil {
					t.Fatalf("unexpected volume: %d", *actual)
				}
				return
			}

			if actual == nil || *actual != tc.expected {
				t.Fatalf("expected volume %d", tc.expected)
			}
		})
	}
}
