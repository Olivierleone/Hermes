package omnibus

import "testing"

func TestPhase7RejectedArtworkDiagnostics(t *testing.T) {
	refs := []MetronSeriesReference{
		{
			MetronID: 100,
			Series:   "Example",
			Number:   "1",
		},
	}

	observations := []ArtworkObservation{
		{
			Page:     12,
			Accepted: false,
			MetronID: 100,
			Distance: 12,
			Gap:      10,
		},
	}

	rows, err := FuseArtworkAndOCR(
		[]int{12, 13},
		observations,
		nil,
		refs,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 2 {
		t.Fatalf("expected two rows, got %d", len(rows))
	}

	rejected := rows[0]

	if rejected.Status != "review" ||
		rejected.MetronID != 0 ||
		!rejected.ReviewRequired {
		t.Fatalf("rejected artwork promoted: %+v", rejected)
	}

	if rejected.Distance == nil ||
		*rejected.Distance != 12 ||
		rejected.Gap == nil ||
		*rejected.Gap != 10 {
		t.Fatal("rejected artwork diagnostics lost")
	}

	missing := rows[1]

	if missing.Distance != nil || missing.Gap != nil {
		t.Fatal("missing observation produced diagnostics")
	}
}

func TestPhase7AcceptedArtworkUnchanged(t *testing.T) {
	rows, err := FuseArtworkAndOCR(
		[]int{12},
		[]ArtworkObservation{
			{
				Page:     12,
				Accepted: true,
				MetronID: 100,
				Distance: 4,
				Gap:      12,
			},
		},
		nil,
		[]MetronSeriesReference{
			{
				MetronID: 100,
				Series:   "Example",
				Number:   "1",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 1 {
		t.Fatal("expected one result")
	}

	row := rows[0]

	if row.Status != "artwork_only" ||
		row.MetronID != 100 ||
		!row.ReviewRequired {
		t.Fatalf("accepted artwork behavior changed: %+v", row)
	}

	if row.Distance == nil || *row.Distance != 4 ||
		row.Gap == nil || *row.Gap != 12 {
		t.Fatal("accepted artwork diagnostics lost")
	}
}
