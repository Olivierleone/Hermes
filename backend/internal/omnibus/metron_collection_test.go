package omnibus

import "testing"

func TestFilterMetronCollection(t *testing.T) {
	refs := []MetronSeriesReference{
		{MetronID: 1, SeriesID: 10, Number: "1"},
		{MetronID: 2, SeriesID: 10, Number: "2"},
		{MetronID: 3, SeriesID: 10, Number: "3"},
		{MetronID: 4, SeriesID: 10, Number: "1/2"},
		{MetronID: 5, SeriesID: 10, Number: "4"},
	}

	filtered, err := FilterMetronCollection(
		refs, []string{"2", "3", "½"},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(filtered) != 3 ||
		filtered[0].MetronID != 2 ||
		filtered[1].MetronID != 3 ||
		filtered[2].MetronID != 4 {
		t.Fatal("Incorrect collection contents", filtered)
	}

	t.Log("Unrelated series issues excluded.")
	t.Log("Collection order preserved.")
	t.Log("Fractional issue normalized.")
}

func TestFilterMetronCollectionRejectsUnsafeContents(t *testing.T) {
	refs := []MetronSeriesReference{
		{MetronID: 1, SeriesID: 10, Number: "1"},
		{MetronID: 2, SeriesID: 10, Number: "2"},
		{MetronID: 3, SeriesID: 10, Number: "2"},
		{MetronID: 4, SeriesID: 20, Number: "3"},
	}

	cases := []struct {
		name     string
		contents []string
	}{
		{"missing issue", []string{"99"}},
		{"ambiguous number", []string{"2"}},
		{"duplicate contents", []string{"1", "1"}},
		{"mixed series", []string{"1", "3"}},
		{"empty contents", nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := FilterMetronCollection(
				refs, tc.contents,
			)

			if err == nil {
				t.Fatal("Unsafe collection accepted")
			}
		})
	}
}
