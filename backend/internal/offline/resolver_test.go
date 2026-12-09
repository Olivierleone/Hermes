package offline

import "testing"

// TestResolveEdition verifies conservative matching,
// variant exclusion and volume isolation.
func TestResolveEdition(t *testing.T) {
	year := 2022
	wrongYear := 2023
	variantOf := int64(1)

	candidates := []Edition{
		{
			ID:        1,
			Series:    "Ultimate X-Men Omnibus",
			Publisher: "Marvel",
			Number:    "1",
			Date:      "2022-10-26",
		},
		{
			ID:          2,
			Series:      "Ultimate X-Men Omnibus",
			Publisher:   "Marvel",
			Number:      "1",
			Date:        "2022-10-26",
			VariantOfID: &variantOf,
		},
		{
			ID:        3,
			Series:    "Ultimate X-Men Omnibus",
			Publisher: "Marvel",
			Number:    "2",
			Date:      "2024-02-28",
		},
		{
			ID:        4,
			Series:    "Ultimate X-Men Omnibus",
			Publisher: "DC",
			Number:    "1",
			Date:      "2022-10-26",
		},
	}

	cases := []struct {
		name    string
		request EditionRequest
		status  string
	}{
		{
			name: "CanonicalEdition",
			request: EditionRequest{
				Series:    "Ultimate X-Men Omnibus",
				Publisher: "Marvel Comics",
				Number:    "001",
				Year:      &year,
			},
			status: "matched",
		},
		{
			name: "WrongYear",
			request: EditionRequest{
				Series:    "Ultimate X-Men Omnibus",
				Publisher: "Marvel",
				Number:    "1",
				Year:      &wrongYear,
			},
			status: "uncertain",
		},
		{
			name: "MissingVolume",
			request: EditionRequest{
				Series:    "Ultimate X-Men Omnibus",
				Publisher: "Marvel",
				Year:      &year,
			},
			status: "missing",
		},
		{
			name: "WrongVolume",
			request: EditionRequest{
				Series:    "Ultimate X-Men Omnibus",
				Publisher: "Marvel",
				Number:    "3",
				Year:      &year,
			},
			status: "missing",
		},
		{
			name: "MissingPublisher",
			request: EditionRequest{
				Series: "Ultimate X-Men Omnibus",
				Number: "1",
				Year:   &year,
			},
			status: "uncertain",
		},
		{
			name: "MissingYear",
			request: EditionRequest{
				Series:    "Ultimate X-Men Omnibus",
				Publisher: "Marvel",
				Number:    "1",
			},
			status: "uncertain",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := ResolveEdition(
				tc.request, candidates,
			)

			if result.Status != tc.status {
				t.Fatalf(
					"status = %s; want %s",
					result.Status, tc.status,
				)
			}

			if tc.status == "matched" &&
				(result.Edition == nil ||
					result.Edition.ID != 1) {
				t.Fatal("incorrect canonical edition")
			}
		})
	}
}

// TestResolveUnnumberedEdition verifies singleton
// matching and rejection of competing editions.
func TestResolveUnnumberedEdition(t *testing.T) {
	year := 2020

	request := EditionRequest{
		Series:    "Absolute Carnage Omnibus",
		Publisher: "Marvel",
		Number:    "None",
		Year:      &year,
	}

	candidate := Edition{
		ID:        2261671,
		Series:    request.Series,
		Publisher: "Marvel",
		Number:    "[nn]",
		Date:      "2020-09-23",
	}

	result := ResolveEdition(
		request, []Edition{candidate},
	)

	if result.Status != "matched" {
		t.Fatalf("unexpected result: %+v", result)
	}

	duplicate := candidate
	duplicate.ID++

	result = ResolveEdition(
		request,
		[]Edition{candidate, duplicate},
	)

	if result.Status != "ambiguous" {
		t.Fatalf("expected ambiguity: %+v", result)
	}
}
