package omnibus

import "testing"

func TestNumberedAnchorFromOCR(t *testing.T) {
	refs := []IssueReference{
		{ID: "a", Series: "Example", Number: "8"},
		{ID: "b", Series: "Example", Number: "9"},
		{ID: "c", Series: "Example", Number: "10"},
	}

	cases := []struct {
		name     string
		boxes    []OCRBox
		expected int
	}{
		{"valid", []OCRBox{{Text: "9", Confidence: .99}}, 9},
		{"low confidence", []OCRBox{{Text: "9", Confidence: .80}}, 0},
		{"unknown number", []OCRBox{{Text: "99", Confidence: .99}}, 0},
		{"conflicting", []OCRBox{
			{Text: "8", Confidence: .99},
			{Text: "9", Confidence: .99},
		}, 0},
		{"duplicate reading", []OCRBox{
			{Text: "9", Confidence: .95},
			{Text: "9", Confidence: .99},
		}, 9},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor, ok := NumberedAnchorFromOCR(
				198,
				OCRResult{Boxes: tc.boxes},
				refs,
			)

			if tc.expected == 0 {
				if ok {
					t.Fatal("Unexpected anchor", anchor)
				}
				return
			}

			if !ok || anchor.Issue != tc.expected ||
				anchor.Page != 198 {
				t.Fatal("Incorrect anchor", anchor)
			}
		})
	}

	duplicate := append(
		append([]IssueReference(nil), refs...),
		IssueReference{
			ID:     "other-run",
			Series: "Different series",
			Number: "9",
		},
	)

	if _, ok := NumberedAnchorFromOCR(
		198,
		OCRResult{
			Boxes: []OCRBox{{Text: "9", Confidence: .99}},
		},
		duplicate,
	); ok {
		t.Fatal("Ambiguous issue number accepted")
	}
}
