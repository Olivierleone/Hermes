package offline

import "testing"

// TestEditionPrintingNumber verifies explicit printing
// normalization without merging unrelated volume numbers.
func TestEditionPrintingNumber(t *testing.T) {
	tests := map[string]string{
		"1 [Fourth Edition]":  "1",
		"01 [Third Edition]":  "1",
		"2 [Second Printing]": "2",
		"3 [2nd Edition]":     "3",
		"#001":                "1",
		"[nn]":                "",
		"1 [Special Edition]": "1 [special edition]",
		"1A":                  "1a",
		"1-2":                 "1-2",
	}

	for input, expected := range tests {
		if got := normalizeEditionNumber(input); got != expected {
			t.Errorf("%q: got %q, want %q", input, got, expected)
		}
	}
}
