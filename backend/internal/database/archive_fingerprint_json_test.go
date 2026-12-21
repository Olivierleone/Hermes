package database

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestArchiveFingerprintJSONPrecision(t *testing.T) {
	const modified int64 = 1780402234027411174

	original := IssueEdition{
		BookID:           "fixture",
		Segment:          39,
		Modified:         modified,
		Size:             1765713293,
		IdentityEvidence: "manual",
	}

	encoded, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(encoded),
		`"modified":"1780402234027411174"`) {
		t.Fatalf("Fingerprint is not lossless: %s", encoded)
	}

	var decoded IssueEdition
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}

	if decoded.Modified != modified {
		t.Fatalf("Fingerprint changed: %d", decoded.Modified)
	}
}

func TestJourneyResumeJSONPrecision(t *testing.T) {
	const modified int64 = 1780402234027411174

	original := JourneyResume{
		BookID:   "fixture",
		Page:     4,
		Modified: modified,
		Size:     1765713293,
	}

	encoded, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(encoded),
		`"modified":"1780402234027411174"`) {
		t.Fatalf("Resume fingerprint is not lossless: %s", encoded)
	}

	var decoded JourneyResume
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}

	if decoded.Modified != modified {
		t.Fatalf("Resume fingerprint changed: %d", decoded.Modified)
	}
}

func TestBookFingerprintJSONPrecision(t *testing.T) {
	book := BookRecord{
		Modified: 1780402234027411174,
	}

	encoded, err := json.Marshal(book)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(encoded),
		`"modified":"1780402234027411174"`) {
		t.Fatalf("Book fingerprint is not lossless: %s", encoded)
	}
}
