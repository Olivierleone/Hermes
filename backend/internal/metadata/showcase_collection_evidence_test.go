package metadata

import "testing"

func TestEvaluateShowcaseCollectionText(t *testing.T) {
	cases := []struct {
		name       string
		text       string
		strong     bool
		references int
	}{
		{
			name:       "Absolute Carnage 1100px",
			text:       "CollectigABSOLUTECARNAGE#1-5 ABSOLUTECARNAGEVS.DEADPOOL1-3 #1-3 #22 #20 #7 #3 MARVEL",
			strong:     true,
			references: 6,
		},
		{
			name:       "Absolute Carnage 1600px",
			text:       "CollectingABSOLUTECARNAGE#1-5;ABSOLUTECARNAGEVS.DEADPOOL#1-3; LETHALPROTECTORS#1-3; MILESMORALES#1-3; SCREAM#1-3; #29-31 MARVEL #2 #8 #14 #11 #20 #7 #3 #15",
			strong:     true,
			references: 14,
		},
		{
			name:       "interior page 400",
			text:       "BRAKKA CUSTOMIZINGGEAR I'MNEVER DONESTEELING MYNERVES AAGH DONEWITH HESITATION WITHFEAR",
			strong:     false,
			references: 0,
		},
		{
			name:       "bonus artwork page 846",
			text:       "Helmets BRIANLEVEL ABSOLUTECARNAGE:SEPARATIONANXIETYCharacterDesigns",
			strong:     false,
			references: 0,
		},
		{
			name:       "publisher alone",
			text:       "MARVEL",
			strong:     false,
			references: 0,
		},
		{
			name:       "insufficient references",
			text:       "MARVEL Collecting #1-3",
			strong:     false,
			references: 1,
		},
		{
			name:       "missing publisher",
			text:       "Collecting #1-3 #4 #5 #6",
			strong:     false,
			references: 4,
		},
		{
			name:       "missing collection wording",
			text:       "MARVEL #1-3 #4 #5 #6",
			strong:     false,
			references: 4,
		},
		{
			name:       "no issue ranges",
			text:       "MARVEL Collecting #1 #2 #3 #4",
			strong:     false,
			references: 4,
		},
		{
			name:       "advertisement with strong evidence",
			text:       "MARVEL Collecting #1-5 #6 #7 #8",
			strong:     true,
			references: 4,
		},
		{
			name:       "empty input",
			text:       "",
			strong:     false,
			references: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateShowcaseCollectionText(tc.text)

			if got.StrongEvidence != tc.strong {
				t.Fatalf("strong evidence: want %v, got %+v", tc.strong, got)
			}

			if got.IssueReferences != tc.references {
				t.Fatalf("references: want %d, got %d", tc.references, got.IssueReferences)
			}
		})
	}
}
