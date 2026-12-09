package archive

import (
	"os"
	"testing"
	"time"
)

func TestRARRetryMissing(t *testing.T) {
	filename, _ := rarDetectionFixture(t)

	if RARRetryDeferred(filename, time.Now()) {
		t.Fatal("Missing retry record accepted")
	}
}

func TestRARRetryPersistentTemporary(t *testing.T) {
	filename, _ := rarDetectionFixture(t)
	now := time.Now()

	if err := SaveRARRetry(
		filename, RARRetryTemporary, now,
	); err != nil {
		t.Fatal(err)
	}

	if !RARRetryDeferred(filename, now) {
		t.Fatal("Temporary retry record missing")
	}

	if !RARRetryDeferred(
		filename, now.Add(30*time.Minute),
	) {
		t.Fatal("Retry expired prematurely")
	}

	if RARRetryDeferred(
		filename, now.Add(time.Hour),
	) {
		t.Fatal("Temporary retry did not expire")
	}
}

func TestRARRetryUnsupportedExpiration(t *testing.T) {
	filename, _ := rarDetectionFixture(t)
	now := time.Now()

	if err := SaveRARRetry(
		filename, RARRetryUnsupported, now,
	); err != nil {
		t.Fatal(err)
	}

	if !RARRetryDeferred(
		filename, now.Add(23*time.Hour),
	) {
		t.Fatal("Unsupported retry expired prematurely")
	}

	if RARRetryDeferred(
		filename, now.Add(24*time.Hour),
	) {
		t.Fatal("Unsupported retry did not expire")
	}
}

func TestRARRetryZIPRemainsDeferred(t *testing.T) {
	filename, _ := rarDetectionFixture(t)
	now := time.Now()

	if err := SaveRARRetry(
		filename, RARRetryZIP, now,
	); err != nil {
		t.Fatal(err)
	}

	if !RARRetryDeferred(
		filename, now.Add(365*24*time.Hour),
	) {
		t.Fatal("Unchanged ZIP archive was retried")
	}
}

func TestRARRetryChangedArchive(t *testing.T) {
	filename, _ := rarDetectionFixture(t)
	now := time.Now()

	if err := SaveRARRetry(
		filename, RARRetryZIP, now,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.Truncate(filename, 8192); err != nil {
		t.Fatal(err)
	}

	if RARRetryDeferred(filename, now) {
		t.Fatal("Changed archive remained deferred")
	}
}

func TestRARRetryChangedModification(t *testing.T) {
	filename, _ := rarDetectionFixture(t)
	now := time.Now()

	if err := SaveRARRetry(
		filename, RARRetryUnsupported, now,
	); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	changed := info.ModTime().Add(time.Minute)

	if err := os.Chtimes(
		filename, changed, changed,
	); err != nil {
		t.Fatal(err)
	}

	if RARRetryDeferred(filename, now) {
		t.Fatal("Modified archive remained deferred")
	}
}

func TestRARRetryClear(t *testing.T) {
	filename, _ := rarDetectionFixture(t)
	now := time.Now()

	if err := SaveRARRetry(
		filename, RARRetryTemporary, now,
	); err != nil {
		t.Fatal(err)
	}

	if err := ClearRARRetry(filename); err != nil {
		t.Fatal(err)
	}

	if RARRetryDeferred(filename, now) {
		t.Fatal("Cleared retry record remained active")
	}

	if err := ClearRARRetry(filename); err != nil {
		t.Fatal("Repeated clear failed:", err)
	}
}

func TestRARRetryMalformedRecords(t *testing.T) {
	cases := map[string]string{
		"invalid JSON":           "{bad",
		"wrong version":          `{"version":999,"reason":"zip","retryAfter":0}`,
		"wrong reason":           `{"version":1,"reason":"unknown","retryAfter":0}`,
		"invalid ZIP expiration": `{"version":1,"reason":"zip","retryAfter":1}`,
		"expired temporary":      `{"version":1,"reason":"temporary","retryAfter":1}`,
		"excessive expiration":   `{"version":1,"reason":"temporary","retryAfter":99999999999}`,
	}

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			filename, _ := rarDetectionFixture(t)

			retry, err := rarRetryPath(filename)
			if err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(
				retry, []byte(data), 0600,
			); err != nil {
				t.Fatal(err)
			}

			if RARRetryDeferred(filename, time.Now()) {
				t.Fatal("Malformed retry record accepted")
			}
		})
	}
}

func TestRARRetryOversizedRecord(t *testing.T) {
	filename, _ := rarDetectionFixture(t)

	retry, err := rarRetryPath(filename)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		retry, make([]byte, maxRARRetryBytes+1), 0600,
	); err != nil {
		t.Fatal(err)
	}

	if RARRetryDeferred(filename, time.Now()) {
		t.Fatal("Oversized retry record accepted")
	}
}

func TestRARRetryInvalidReason(t *testing.T) {
	filename, _ := rarDetectionFixture(t)

	if err := SaveRARRetry(
		filename, "invalid", time.Now(),
	); err == nil {
		t.Fatal("Invalid retry reason accepted")
	}
}

func TestRARRetryDisabled(t *testing.T) {
	filename, _ := rarDetectionFixture(t)
	now := time.Now()

	if err := SaveRARRetry(
		filename, RARRetryZIP, now,
	); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HERMES_RAR_INDEX_DIR", "")

	if RARRetryDeferred(filename, now) {
		t.Fatal("Disabled retry storage remained active")
	}
}

func TestRARRetryPreservesExistingIndex(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	index := createDetectionIndex(
		t, filename, directory,
	)

	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}

	if err := SaveRARRetry(
		filename, RARRetryTemporary, time.Now(),
	); err != nil {
		t.Fatal(err)
	}

	if err := ClearRARRetry(filename); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}

	if string(before) != string(after) {
		t.Fatal("Retry operations modified persistent index")
	}
}
