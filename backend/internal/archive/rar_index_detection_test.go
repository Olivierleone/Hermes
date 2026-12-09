package archive

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func rarDetectionFixture(t *testing.T) (string, string) {
	t.Helper()

	directory := filepath.Join(t.TempDir(), "indexes")

	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "comic.cbr")

	if err := os.WriteFile(
		filename, []byte("synthetic archive"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HERMES_RAR_INDEX_DIR", directory)

	return filename, directory
}

func createDetectionIndex(
	t *testing.T,
	filename, directory string,
) string {
	t.Helper()

	absolute, err := filepath.Abs(filename)
	if err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(absolute)
	if err != nil {
		t.Fatal(err)
	}

	index := persistentRARIndexPath(
		directory, absolute, info,
	)

	if err := os.WriteFile(
		index, []byte("index candidate"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	return index
}

func TestRARDetectionPreservesExistingKeys(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	absolute, err := filepath.Abs(filename)
	if err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(absolute)
	if err != nil {
		t.Fatal(err)
	}

	oldIdentity := fmt.Sprintf(
		"%s\x00%d\x00%d",
		absolute,
		info.Size(),
		info.ModTime().UnixNano(),
	)

	oldIdentity += "\x00" + persistentRARIdentity(info)

	digest := sha256.Sum256([]byte(oldIdentity))

	expected := filepath.Join(
		directory, fmt.Sprintf("%x.ridx", digest),
	)

	actual := persistentRARIndexPath(
		directory, absolute, info,
	)

	if actual != expected {
		t.Fatal("Existing cache fingerprint changed")
	}
}

func TestRARDetectionMissingIndex(t *testing.T) {
	filename, _ := rarDetectionFixture(t)

	if RARIndexPresent(filename) {
		t.Fatal("Missing index reported present")
	}
}

func TestRARDetectionExistingIndex(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	createDetectionIndex(t, filename, directory)

	if !RARIndexPresent(filename) {
		t.Fatal("Existing index not detected")
	}
}

func TestRARDetectionChangedArchive(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	createDetectionIndex(t, filename, directory)

	if err := os.Truncate(filename, 4096); err != nil {
		t.Fatal(err)
	}

	if RARIndexPresent(filename) {
		t.Fatal("Outdated index reported current")
	}
}

func TestRARDetectionChangedModification(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	createDetectionIndex(t, filename, directory)

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	modified := info.ModTime().Add(time.Minute)

	if err := os.Chtimes(
		filename, modified, modified,
	); err != nil {
		t.Fatal(err)
	}

	if RARIndexPresent(filename) {
		t.Fatal("Stale modification fingerprint accepted")
	}
}

func TestRARDetectionDeletedArchive(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	createDetectionIndex(t, filename, directory)

	if err := os.Remove(filename); err != nil {
		t.Fatal(err)
	}

	if RARIndexPresent(filename) {
		t.Fatal("Deleted archive reported indexed")
	}
}

func TestRARDetectionEmptyIndex(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	index := createDetectionIndex(
		t, filename, directory,
	)

	if err := os.Truncate(index, 0); err != nil {
		t.Fatal(err)
	}

	if RARIndexPresent(filename) {
		t.Fatal("Empty index accepted")
	}
}

func TestRARDetectionOversizedIndex(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	index := createDetectionIndex(
		t, filename, directory,
	)

	if err := os.Truncate(
		index, maxPersistentRARIndex+1,
	); err != nil {
		t.Fatal(err)
	}

	if RARIndexPresent(filename) {
		t.Fatal("Oversized index accepted")
	}
}

func TestRARDetectionDisabled(t *testing.T) {
	filename, directory := rarDetectionFixture(t)

	createDetectionIndex(t, filename, directory)

	t.Setenv("HERMES_RAR_INDEX_DIR", "")

	if RARIndexPresent(filename) {
		t.Fatal("Disabled indexing reported active")
	}
}
