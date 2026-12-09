package rardecode

import (
	"testing"
)

func directoryIndexFixture(
	t *testing.T,
	checksum []byte,
) (string, hermesIndex) {
	t.Helper()

	filename, index := indexFixture(t)

	directory := hermesIndexEntry{
		Header: FileHeader{
			Name:  "Comic",
			IsDir: true,
		},
		DataOffset: 64,
		Decoder:    decodeNone,
		Checksum:   checksum,
	}

	index.Entries[0].Header.Name = "Comic/001.jpg"

	index.Entries = append(
		[]hermesIndexEntry{directory},
		index.Entries...,
	)

	return filename, index
}

func TestHermesDirectoryWithoutChecksum(t *testing.T) {
	filename, index := directoryIndexFixture(t, nil)

	files, err := RestoreHermesIndex(
		filename, encodeTestIndex(t, index),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 2 ||
		!files[0].IsDir ||
		files[0].Name != "Comic" ||
		files[1].Name != "Comic/001.jpg" {
		t.Fatal("Directory metadata not preserved")
	}

	if files[0].blocks.firstBlock().hash != nil {
		t.Fatal("Unexpected directory checksum")
	}

	if files[1].blocks.firstBlock().hash == nil {
		t.Fatal("Regular file checksum was lost")
	}
}

func TestHermesDirectoryWithChecksum(t *testing.T) {
	filename, index := directoryIndexFixture(
		t, []byte{0, 0, 0, 0},
	)

	files, err := RestoreHermesIndex(
		filename, encodeTestIndex(t, index),
	)

	if err != nil {
		t.Fatal(err)
	}

	if files[0].blocks.firstBlock().hash == nil {
		t.Fatal("Directory checksum was lost")
	}
}

func TestHermesDirectoryRoundTrip(t *testing.T) {
	filename, index := directoryIndexFixture(t, nil)

	original, err := RestoreHermesIndex(
		filename, encodeTestIndex(t, index),
	)

	if err != nil {
		t.Fatal(err)
	}

	encoded, err := EncodeHermesIndex(
		filename, original,
	)

	if err != nil {
		t.Fatal(err)
	}

	restored, err := RestoreHermesIndex(
		filename, encoded,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(restored) != 2 ||
		!restored[0].IsDir ||
		restored[1].IsDir ||
		restored[1].Name != "Comic/001.jpg" {
		t.Fatal("Directory round-trip mismatch")
	}
}

func TestHermesDirectoryInvalidEntries(t *testing.T) {
	cases := map[string]func(*hermesIndexEntry){
		"packed directory data": func(e *hermesIndexEntry) {
			e.Header.PackedSize = 16
		},
		"unpacked directory data": func(e *hermesIndexEntry) {
			e.Header.UnPackedSize = 16
		},
		"compressed directory": func(e *hermesIndexEntry) {
			e.Decoder = decode29Ver
		},
		"invalid checksum length": func(e *hermesIndexEntry) {
			e.Checksum = []byte{1, 2}
		},
		"encrypted directory": func(e *hermesIndexEntry) {
			e.Header.Encrypted = true
		},
		"solid directory": func(e *hermesIndexEntry) {
			e.Header.Solid = true
		},
		"redirected directory": func(e *hermesIndexEntry) {
			e.Header.LinkType = 1
		},
		"invalid offset": func(e *hermesIndexEntry) {
			e.DataOffset = -1
		},
		"outside archive": func(e *hermesIndexEntry) {
			e.DataOffset = 5000
		},
		"empty name": func(e *hermesIndexEntry) {
			e.Header.Name = ""
		},
		"unknown size": func(e *hermesIndexEntry) {
			e.Header.UnKnownSize = true
		},
		"oversized dictionary": func(e *hermesIndexEntry) {
			e.WindowSize = DefaultMaxDictionarySize + 1
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			filename, index := directoryIndexFixture(t, nil)

			mutate(&index.Entries[0])

			_, err := RestoreHermesIndex(
				filename, encodeTestIndex(t, index),
			)

			if err == nil {
				t.Fatal("Invalid directory index accepted")
			}
		})
	}
}

func TestHermesDirectoryDoesNotRelaxPageChecksum(t *testing.T) {
	filename, index := directoryIndexFixture(t, nil)

	index.Entries[1].Checksum = nil

	_, err := RestoreHermesIndex(
		filename, encodeTestIndex(t, index),
	)

	if err == nil {
		t.Fatal("Regular page accepted without checksum")
	}
}
