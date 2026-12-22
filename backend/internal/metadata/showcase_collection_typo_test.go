package metadata

import "testing"

func TestShowcaseCollectionOCRSpelling(t *testing.T) {
	text := "ColectingABSOLUTECARNAGE1-5: " +
		"ABSOLUTECARNAGEVSDEADPOOL#1-3 " +
		"MILESMORALES#1-3 SCREAM#1-3 " +
		"AMAZINGSPIDER-MAN(2018)#29-31 " +
		"MARVEL IMMORTAL HULK #20.INVADERS (2019)#7"

	evidence := EvaluateShowcaseCollectionText(text)

	if !evidence.StrongEvidence {
		t.Fatalf("expected strong evidence: %+v", evidence)
	}
}

func TestShowcaseCollectionOCRSpellingInsufficientEvidence(t *testing.T) {
	evidence := EvaluateShowcaseCollectionText(
		"MARVEL Colecting amazing stories #1",
	)

	if evidence.StrongEvidence {
		t.Fatal("spelling tolerance bypassed evidence requirements")
	}
}
