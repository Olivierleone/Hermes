package archive

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func createTestCBZ(t *testing.T) string {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "test.cbz")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	entries := []string{
		"page10.jpg",
		"page2.jpg",
		"page1.jpg",
		"ComicInfo.xml",
		"__MACOSX/ignored.jpg",
		".hidden.jpg",
	}

	for _, name := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write([]byte(name)); err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	return filename
}

func TestPageCount(t *testing.T) {
	book, err := OpenCBZ(createTestCBZ(t))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	if book.PageCount() != 3 {
		t.Fatalf("expected 3 pages, got %d", book.PageCount())
	}
}

func TestNaturalPageOrder(t *testing.T) {
	book, err := OpenCBZ(createTestCBZ(t))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	expected := []string{
		"page1.jpg",
		"page2.jpg",
		"page10.jpg",
	}

	for index, want := range expected {
		got, err := book.PageName(index)
		if err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Fatalf("expected %s, got %s", want, got)
		}
	}
}

func TestRandomPageAccess(t *testing.T) {
	book, err := OpenCBZ(createTestCBZ(t))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	page, err := book.OpenPage(2)
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()

	data, err := io.ReadAll(page)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "page10.jpg" {
		t.Fatal("incorrect page contents")
	}
}

func TestInvalidPage(t *testing.T) {
	book, err := OpenCBZ(createTestCBZ(t))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	for _, index := range []int{-1, 3, 9999} {
		page, err := book.OpenPage(index)
		if err == nil {
			page.Close()
			t.Fatalf("expected error for page %d", index)
		}
	}
}

func TestMissingArchive(t *testing.T) {
	book, err := OpenCBZ(filepath.Join(t.TempDir(), "missing.cbz"))
	if err == nil {
		book.Close()
		t.Fatal("expected missing archive error")
	}
}
