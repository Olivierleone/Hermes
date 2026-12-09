package archive

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestRARIndexStorageRoundTrip(t *testing.T) {
	directory := t.TempDir()
	filename := filepath.Join(directory, "test.ridx")

	expected := []byte("hermes-persistent-index")

	if err := writeRARIndex(
		directory, filename, expected,
	); err != nil {
		t.Fatal(err)
	}

	actual, err := readRARIndex(filename)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(expected, actual) {
		t.Fatal("Index contents changed")
	}
}

func TestRARIndexStorageReplacement(t *testing.T) {
	directory := t.TempDir()
	filename := filepath.Join(directory, "test.ridx")

	for _, data := range [][]byte{
		[]byte("corrupted-old-index"),
		[]byte("replacement-index"),
	} {
		if err := writeRARIndex(
			directory, filename, data,
		); err != nil {
			t.Fatal(err)
		}
	}

	actual, err := readRARIndex(filename)
	if err != nil {
		t.Fatal(err)
	}

	if string(actual) != "replacement-index" {
		t.Fatal("Index replacement failed")
	}
}

func TestRARIndexStorageRejectsEmpty(t *testing.T) {
	directory := t.TempDir()
	filename := filepath.Join(directory, "empty.ridx")

	if err := writeRARIndex(
		directory, filename, nil,
	); err == nil {
		t.Fatal("Empty index accepted")
	}

	if err := os.WriteFile(
		filename, nil, 0600,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := readRARIndex(filename); err == nil {
		t.Fatal("Empty index read accepted")
	}
}

func TestRARIndexStorageRejectsOversized(t *testing.T) {
	directory := t.TempDir()
	filename := filepath.Join(directory, "large.ridx")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	err = file.Truncate(maxPersistentRARIndex + 1)
	closeErr := file.Close()

	if err != nil {
		t.Fatal(err)
	}

	if closeErr != nil {
		t.Fatal(closeErr)
	}

	if _, err := readRARIndex(filename); err == nil {
		t.Fatal("Oversized index read accepted")
	}
}

func TestRARIndexStorageRejectsDirectory(t *testing.T) {
	if _, err := readRARIndex(t.TempDir()); err == nil {
		t.Fatal("Directory accepted as index")
	}
}

func TestRARIndexStorageConcurrentWriters(t *testing.T) {
	directory := t.TempDir()
	filename := filepath.Join(directory, "shared.ridx")

	expected := bytes.Repeat(
		[]byte("hermes-index"), 1024,
	)

	var wg sync.WaitGroup

	failures := make(chan error, 16)

	for i := 0; i < 16; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if err := writeRARIndex(
				directory, filename, expected,
			); err != nil {
				failures <- err
			}
		}()
	}

	wg.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	actual, err := readRARIndex(filename)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(actual, expected) {
		t.Fatal("Concurrent writes corrupted index")
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatal("Temporary index files leaked")
	}
}

func TestRARIndexStorageMissingFile(t *testing.T) {
	filename := filepath.Join(
		t.TempDir(), "missing.ridx",
	)

	if _, err := readRARIndex(filename); err == nil {
		t.Fatal("Missing index accepted")
	}
}

func TestRARIndexStorageFailedWriteCleanup(t *testing.T) {
	directory := t.TempDir()
	filename := filepath.Join(directory, "blocked.ridx")

	if err := os.Mkdir(filename, 0700); err != nil {
		t.Fatal(err)
	}

	if err := writeRARIndex(
		directory, filename, []byte("test"),
	); err == nil {
		t.Fatal("Expected write failure")
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatal("Failed write leaked temporary files")
	}
}
