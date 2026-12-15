package archive

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCBZVerifiedFileHandle(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "verified.cbz")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	page, err := writer.Create("001.jpg")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := page.Write([]byte("verified page")); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	book, err := OpenCBZFile(handle)
	if err != nil {
		t.Fatal(err)
	}

	if book.PageCount() != 1 {
		book.Close()
		t.Fatal("Wrong page count")
	}

	stream, err := book.OpenPage(0)
	if err != nil {
		book.Close()
		t.Fatal(err)
	}

	data, err := io.ReadAll(stream)
	stream.Close()

	if err != nil || string(data) != "verified page" {
		book.Close()
		t.Fatal("Verified handle extraction failed")
	}

	if err := book.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := handle.Stat(); err == nil {
		t.Fatal("Archive handle was not closed")
	}

	t.Log("Verified file-handle extraction passed.")
	t.Log("File ownership and cleanup verified.")
}

func TestCBZVerifiedFileHandleFailure(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "invalid.cbz")

	if err := os.WriteFile(
		filename, []byte("invalid archive"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	if book, err := OpenCBZFile(handle); err == nil {
		book.Close()
		t.Fatal("Invalid archive accepted")
	}

	if _, err := handle.Stat(); err == nil {
		t.Fatal("File handle leaked after failed opening")
	}

	t.Log("Invalid archive rejected without handle leak.")
}
