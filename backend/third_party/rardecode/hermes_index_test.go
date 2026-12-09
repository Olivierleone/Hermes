package rardecode

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func encodeTestIndex(t *testing.T, index hermesIndex) []byte {
	t.Helper()

	payload, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}

	hash := sha256.Sum256(payload)

	return append(hash[:], payload...)
}

// Synthetic fixture tests index validation only.
// It is not a valid compressed RAR archive.
func indexFixture(t *testing.T) (string, hermesIndex) {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "fixture.cbr")

	if err := os.WriteFile(
		filename, make([]byte, 4096), 0600,
	); err != nil {
		t.Fatal(err)
	}

	stat, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	index := hermesIndex{
		Version:  hermesIndexVersion,
		Path:     filename,
		Size:     stat.Size(),
		Modified: stat.ModTime().UnixNano(),
		Entries: []hermesIndexEntry{
			{
				Header: FileHeader{
					Name:         "001.jpg",
					PackedSize:   128,
					UnPackedSize: 128,
				},
				DataOffset: 128,
				Decoder:    decodeNone,
				Checksum:   []byte{1, 2, 3, 4},
			},
		},
	}

	return filename, index
}

func TestHermesIndexValidStructure(t *testing.T) {
	filename, index := indexFixture(t)

	files, err := RestoreHermesIndex(
		filename, encodeTestIndex(t, index),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 || files[0].Name != "001.jpg" {
		t.Fatal("Restored entry mismatch")
	}
}

func TestHermesIndexInvalidEntries(t *testing.T) {
	cases := map[string]func(*hermesIndex){
		"wrong version": func(i *hermesIndex) {
			i.Version++
		},
		"wrong path": func(i *hermesIndex) {
			i.Path += ".other"
		},
		"wrong size": func(i *hermesIndex) {
			i.Size++
		},
		"wrong modification": func(i *hermesIndex) {
			i.Modified++
		},
		"negative offset": func(i *hermesIndex) {
			i.Entries[0].DataOffset = -1
		},
		"offset outside archive": func(i *hermesIndex) {
			i.Entries[0].DataOffset = 5000
		},
		"packed data outside archive": func(i *hermesIndex) {
			i.Entries[0].Header.PackedSize = 5000
		},
		"negative packed size": func(i *hermesIndex) {
			i.Entries[0].Header.PackedSize = -1
		},
		"negative unpacked size": func(i *hermesIndex) {
			i.Entries[0].Header.UnPackedSize = -1
		},
		"invalid decoder": func(i *hermesIndex) {
			i.Entries[0].Decoder = 999999
		},
		"invalid checksum": func(i *hermesIndex) {
			i.Entries[0].Checksum = nil
		},
		"solid archive": func(i *hermesIndex) {
			i.Entries[0].Header.Solid = true
		},
		"encrypted archive": func(i *hermesIndex) {
			i.Entries[0].Header.Encrypted = true
		},
		"encrypted header": func(i *hermesIndex) {
			i.Entries[0].Header.HeaderEncrypted = true
		},
		"overlapping entries": func(i *hermesIndex) {
			i.Entries = append(i.Entries, i.Entries[0])
		},
		"empty index": func(i *hermesIndex) {
			i.Entries = nil
		},
		"oversized dictionary": func(i *hermesIndex) {
			i.Entries[0].WindowSize =
				DefaultMaxDictionarySize + 1
		},
		"unknown unpacked size": func(i *hermesIndex) {
			i.Entries[0].Header.UnKnownSize = true
		},
		"redirected entry": func(i *hermesIndex) {
			i.Entries[0].Header.LinkType = 1
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			filename, index := indexFixture(t)

			mutate(&index)

			_, err := RestoreHermesIndex(
				filename,
				encodeTestIndex(t, index),
			)

			if err == nil {
				t.Fatal("Invalid index accepted")
			}
		})
	}
}

func TestHermesIndexArchiveChanged(t *testing.T) {
	filename, index := indexFixture(t)
	data := encodeTestIndex(t, index)

	modified := time.Unix(0, index.Modified).
		Add(10 * time.Second)

	if err := os.Chtimes(
		filename, modified, modified,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := RestoreHermesIndex(
		filename, data,
	); err == nil {
		t.Fatal("Stale index accepted")
	}
}

func TestHermesIndexArchiveResized(t *testing.T) {
	filename, index := indexFixture(t)
	data := encodeTestIndex(t, index)

	if err := os.Truncate(filename, 8192); err != nil {
		t.Fatal(err)
	}

	if _, err := RestoreHermesIndex(
		filename, data,
	); err == nil {
		t.Fatal("Resized archive index accepted")
	}
}

func TestHermesIndexCorruption(t *testing.T) {
	filename, index := indexFixture(t)
	data := encodeTestIndex(t, index)

	data[len(data)-1] ^= 1

	if _, err := RestoreHermesIndex(
		filename, data,
	); err == nil {
		t.Fatal("Corrupted index accepted")
	}
}

func TestHermesIndexTruncated(t *testing.T) {
	filename, index := indexFixture(t)
	data := encodeTestIndex(t, index)

	if _, err := RestoreHermesIndex(
		filename, data[:len(data)/2],
	); err == nil {
		t.Fatal("Truncated index accepted")
	}
}

func TestHermesIndexOversized(t *testing.T) {
	filename, _ := indexFixture(t)

	data := make([]byte, hermesMaxIndexBytes+1)

	if _, err := RestoreHermesIndex(
		filename, data,
	); err == nil {
		t.Fatal("Oversized index accepted")
	}
}
