package rardecode

import "testing"

func TestHermesDictionarySecurityLimit(t *testing.T) {
	const expected = 256 << 20

	if DefaultMaxDictionarySize != expected {
		t.Fatal("Unexpected default dictionary limit")
	}

	if getOptions(nil).maxDictSize != expected {
		t.Fatal("Default decoder limit not enforced")
	}

	entry := hermesIndexEntry{
		Header: FileHeader{
			Name:         "page.jpg",
			PackedSize:   1024,
			UnPackedSize: 4096,
		},
		DataOffset: 128,
		WindowSize: expected,
		Decoder:    decode50Ver,
		Checksum:   make([]byte, 4),
	}

	if !validHermesEntry(entry, 8192) {
		t.Fatal("Valid dictionary boundary rejected")
	}

	entry.WindowSize = expected + 1

	if validHermesEntry(entry, 8192) {
		t.Fatal("Oversized dictionary accepted")
	}

	entry.WindowSize = 4 << 30

	if validHermesEntry(entry, 8192) {
		t.Fatal("Legacy oversized dictionary accepted")
	}

	t.Log("Default dictionary limit verified.")
	t.Log("Valid dictionary boundary accepted.")
	t.Log("Oversized persistent index entries rejected.")
	t.Log("RAR DICTIONARY SECURITY PASSED")
}
