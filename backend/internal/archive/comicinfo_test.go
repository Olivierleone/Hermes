package archive

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// comicInfoTestEntry represents an entry in a test archive.
type comicInfoTestEntry struct {
	name string
	data string
}

// createComicInfoTestArchive builds an isolated ZIP archive
// containing the supplied metadata and other test entries.
func createComicInfoTestArchive(
	t *testing.T,
	entries []comicInfoTestEntry,
) string {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "metadata.cbz")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	writer := zip.NewWriter(file)

	for _, entry := range entries {
		stream, err := writer.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := stream.Write([]byte(entry.data)); err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	return filename
}

// TestReadComicInfo verifies metadata selection and bounded
// extraction without requiring a complete image index.
func TestReadComicInfo(t *testing.T) {
	const xml = "<ComicInfo><Series>Spider-Man</Series></ComicInfo>"

	tests := []struct {
		name    string
		entries []comicInfoTestEntry
		want    string
		wantErr error
	}{
		{
			name: "RootMetadata",
			entries: []comicInfoTestEntry{
				{"ComicInfo.xml", xml},
				{"001.jpg", "test image"},
			},
			want: xml,
		},
		{
			name: "CaseInsensitive",
			entries: []comicInfoTestEntry{
				{"COMICINFO.XML", xml},
			},
			want: xml,
		},
		{
			name: "NestedMetadata",
			entries: []comicInfoTestEntry{
				{"Volume 01/ComicInfo.xml", xml},
			},
			want: xml,
		},
		{
			name: "RootPreferred",
			entries: []comicInfoTestEntry{
				{"Volume/ComicInfo.xml", "nested metadata"},
				{"ComicInfo.xml", xml},
			},
			want: xml,
		},
		{
			name: "RootResolvesNestedAmbiguity",
			entries: []comicInfoTestEntry{
				{"First/ComicInfo.xml", "first"},
				{"Second/ComicInfo.xml", "second"},
				{"ComicInfo.xml", xml},
			},
			want: xml,
		},
		{
			name: "MissingMetadata",
			entries: []comicInfoTestEntry{
				{"001.jpg", "test image"},
			},
			wantErr: ErrComicInfoNotFound,
		},
		{
			name: "IgnoreMacOSMetadata",
			entries: []comicInfoTestEntry{
				{"__MACOSX/ComicInfo.xml", xml},
			},
			wantErr: ErrComicInfoNotFound,
		},
		{
			name: "IgnoreHiddenDirectory",
			entries: []comicInfoTestEntry{
				{".hidden/ComicInfo.xml", xml},
			},
			wantErr: ErrComicInfoNotFound,
		},
		{
			name: "IgnoreTraversalEntry",
			entries: []comicInfoTestEntry{
				{"../ComicInfo.xml", xml},
			},
			wantErr: ErrComicInfoNotFound,
		},
		{
			name: "DuplicateRootMetadata",
			entries: []comicInfoTestEntry{
				{"ComicInfo.xml", xml},
				{"comicinfo.xml", xml},
			},
			wantErr: ErrAmbiguousComicInfo,
		},
		{
			name: "AmbiguousNestedMetadata",
			entries: []comicInfoTestEntry{
				{"First/ComicInfo.xml", xml},
				{"Second/ComicInfo.xml", xml},
			},
			wantErr: ErrAmbiguousComicInfo,
		},
		{
			name: "OversizedMetadata",
			entries: []comicInfoTestEntry{
				{
					"ComicInfo.xml",
					strings.Repeat("x", MaxComicInfoSize+1),
				},
			},
			wantErr: ErrComicInfoTooLarge,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filename := createComicInfoTestArchive(
				t, test.entries,
			)

			data, err := ReadComicInfo(filename)

			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf(
						"expected %v, got %v",
						test.wantErr, err,
					)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if string(data) != test.want {
				t.Fatalf("unexpected metadata: %s", data)
			}
		})
	}
}

// TestComicInfoReadLimit verifies that decompression limits
// are enforced even without trustworthy archive size headers.
func TestComicInfoReadLimit(t *testing.T) {
	exact := strings.Repeat("x", MaxComicInfoSize)

	data, err := readBoundedComicInfo(
		strings.NewReader(exact),
	)

	if err != nil || len(data) != MaxComicInfoSize {
		t.Fatal("valid maximum-size metadata rejected")
	}

	_, err = readBoundedComicInfo(
		strings.NewReader(exact + "x"),
	)

	if !errors.Is(err, ErrComicInfoTooLarge) {
		t.Fatalf("expected size limit rejection, got %v", err)
	}
}

// TestComicInfoMissingArchive verifies missing files
// are reported as errors rather than missing metadata.
func TestComicInfoMissingArchive(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.cbz")

	_, err := ReadComicInfo(filename)

	if err == nil || errors.Is(err, ErrComicInfoNotFound) {
		t.Fatal("missing archive incorrectly classified")
	}
}
