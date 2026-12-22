package metadata

import "testing"

func TestEvaluateBackCoverText(t *testing.T) {
	cases := []struct {
		name string
		text string
		want BackCoverEvidence
	}{
		{
			name: "complete back cover",
			text: "MARVEL Collecting Absolute Carnage. Copyright 2020. ISBN 978-1-302-92333-3",
			want: BackCoverEvidence{
				Publisher: true,
				Copyright: true,
				ISBN:      true,
				Synopsis:  true,
				Score:     8,
			},
		},
		{
			name: "ordinary comic dialogue",
			text: "Peter, we need to get out of here!",
			want: BackCoverEvidence{},
		},
		{
			name: "publisher logo alone",
			text: "MARVEL",
			want: BackCoverEvidence{
				Publisher: true,
				Score:     1,
			},
		},
		{
			name: "copyright page",
			text: "Marvel Comics. All rights reserved. Printed in Canada.",
			want: BackCoverEvidence{
				Publisher: true,
				Copyright: true,
				Score:     3,
			},
		},
		{
			name: "advertisement",
			text: "Marvel. Collecting your favorite stories. ISBN 978-1-302-92333-3",
			want: BackCoverEvidence{
				Publisher: true,
				ISBN:      true,
				Synopsis:  true,
				Score:     6,
			},
		},
		{
			name: "multiline OCR",
			text: "MARVEL\nAll rights\nreserved\nCollecting",
			want: BackCoverEvidence{
				Publisher: true,
				Copyright: true,
				Synopsis:  true,
				Score:     5,
			},
		},
		{
			name: "unrelated number",
			text: "1234567890123",
			want: BackCoverEvidence{},
		},
		{
			name: "empty OCR result",
			text: "",
			want: BackCoverEvidence{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateBackCoverText(tc.text)

			if got != tc.want {
				t.Fatalf("expected %+v, got %+v", tc.want, got)
			}
		})
	}
}
