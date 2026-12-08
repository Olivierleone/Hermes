package archive

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDetectFormat verifies signature detection for ZIP and RAR
// archives, including incorrect extensions and invalid headers.
func TestDetectFormat(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected string
	}{
		{
			"normal.cbz",
			[]byte{0x50, 0x4b, 0x03, 0x04},
			"cbz",
		},
		{
			"normal.cbr",
			[]byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00},
			"cbr",
		},
		{
			"rar5.cbr",
			[]byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x01, 0x00},
			"cbr",
		},
		{
			"zip_with_wrong_extension.cbr",
			[]byte{0x50, 0x4b, 0x03, 0x04},
			"cbz",
		},
		{
			"rar_with_wrong_extension.cbz",
			[]byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00},
			"cbr",
		},
		{
			"invalid.cbz",
			[]byte("not an archive"),
			"",
		},
		{
			"empty.cbr",
			[]byte{},
			"",
		},
		{
			"truncated.cbr",
			[]byte{0x52, 0x61, 0x72},
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), tt.name)

			if err := os.WriteFile(filename, tt.data, 0600); err != nil {
				t.Fatal(err)
			}

			format, err := DetectFormat(filename)

			if tt.expected == "" {
				if err == nil {
					t.Fatal("expected format detection error")
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if format != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, format)
			}
		})
	}
}

// TestDetectMissingFile verifies that a nonexistent archive
// produces a format detection error.
func TestDetectMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.cbz")

	if _, err := DetectFormat(filename); err == nil {
		t.Fatal("expected missing file error")
	}
}
