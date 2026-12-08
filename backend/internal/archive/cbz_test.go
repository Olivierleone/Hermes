package archive

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// createTestCBZ builds a temporary ZIP archive containing unordered
// page entries and files that the archive reader should exclude.
// Test entries contain filename text rather than actual image data.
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

// TestPageCount verifies that only supported page entries are counted.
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

// TestNaturalPageOrder verifies that numbered pages are returned
// in natural reading order rather than alphabetical order.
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

// TestRandomPageAccess verifies that an indexed page can be opened
// directly and that its original contents are returned.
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

// TestInvalidPage verifies that negative and out-of-range page
// indexes are rejected.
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

// TestMissingArchive verifies that opening a nonexistent CBZ
// archive returns an error.
func TestMissingArchive(t *testing.T) {
	book, err := OpenCBZ(filepath.Join(t.TempDir(), "missing.cbz"))
	if err == nil {
		book.Close()
		t.Fatal("expected missing archive error")
	}
}
