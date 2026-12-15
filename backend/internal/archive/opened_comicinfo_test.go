package archive

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

const reuseComicInfoXML = "<ComicInfo><Title>Hermes</Title></ComicInfo>"

func createComicInfoReuseFixture(
	t testing.TB,
	pages int,
	metadata string,
) (AuthorizedSource, int64, int64) {
	t.Helper()

	root := t.TempDir()
	t.Setenv("HERMES_ALLOWED_ROOTS", root)

	filename := filepath.Join(root, "omnibus.cbz")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	for i := 1; i <= pages; i++ {
		entry, err := writer.Create(
			fmt.Sprintf("%05d.jpg", i),
		)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write(
			[]byte("synthetic page"),
		); err != nil {
			t.Fatal(err)
		}
	}

	if metadata != "" {
		entry, err := writer.Create("ComicInfo.xml")
		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write(
			[]byte(metadata),
		); err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	return AuthorizedSource{
		Path:      filename,
		RootPath:  root,
		LibraryID: "benchmark-library",
	}, info.Size(), info.ModTime().UnixNano()
}

func TestOpenedComicInfoReuse(t *testing.T) {
	source, size, modified :=
		createComicInfoReuseFixture(
			t, 100, reuseComicInfoXML,
		)

	book, err := OpenAuthorized(
		source, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	expected, err := ReadAuthorizedComicInfo(
		source, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10; i++ {
		actual, err := ReadOpenedComicInfo(book)

		if err != nil ||
			!bytes.Equal(actual, expected) {
			t.Fatalf("Metadata mismatch: %v", err)
		}
	}

	stream, err := book.OpenPage(0)
	if err != nil {
		t.Fatal(err)
	}

	data, err := io.ReadAll(stream)
	stream.Close()

	if err != nil ||
		string(data) != "synthetic page" {
		t.Fatal("Reader unusable after metadata extraction")
	}

	t.Log("Metadata output is byte-for-byte identical.")
	t.Log("Repeated XML extraction passed.")
	t.Log("Archive remains open and readable.")
}

func TestOpenedComicInfoMissing(t *testing.T) {
	source, size, modified :=
		createComicInfoReuseFixture(t, 10, "")

	book, err := OpenAuthorized(
		source, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	_, err = ReadOpenedComicInfo(book)

	if !errors.Is(err, ErrComicInfoNotFound) {
		t.Fatalf("Unexpected error: %v", err)
	}
}

func BenchmarkComicInfoReopen(b *testing.B) {
	source, size, modified :=
		createComicInfoReuseFixture(
			b, 1500, reuseComicInfoXML,
		)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		data, err := ReadAuthorizedComicInfo(
			source, size, modified,
		)

		if err != nil ||
			string(data) != reuseComicInfoXML {
			b.Fatal("Metadata extraction failed:", err)
		}
	}
}

func BenchmarkComicInfoReuse(b *testing.B) {
	source, size, modified :=
		createComicInfoReuseFixture(
			b, 1500, reuseComicInfoXML,
		)

	book, err := OpenAuthorized(
		source, size, modified,
	)
	if err != nil {
		b.Fatal(err)
	}
	defer book.Close()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		data, err := ReadOpenedComicInfo(book)

		if err != nil ||
			string(data) != reuseComicInfoXML {
			b.Fatal("Metadata extraction failed:", err)
		}
	}
}
