package archive

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestAuthorizedArchiveOpen(t *testing.T) {
	directory := t.TempDir()

	t.Setenv("HERMES_ALLOWED_ROOTS", directory)

	filename := filepath.Join(directory, "comic.cbz")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	page, err := writer.Create("001.jpg")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := page.Write([]byte("authorized page")); err != nil {
		t.Fatal(err)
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

	source := AuthorizedSource{
		Path:      filename,
		RootPath:  directory,
		LibraryID: "test",
	}

	book, err := OpenAuthorized(
		source,
		info.Size(),
		info.ModTime().UnixNano(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	if book.PageCount() != 1 {
		t.Fatal("Unexpected page count")
	}

	stream, err := book.OpenPage(0)
	if err != nil {
		t.Fatal(err)
	}

	data, err := io.ReadAll(stream)
	stream.Close()

	if err != nil || string(data) != "authorized page" {
		t.Fatal("Authorized page extraction failed")
	}

	if err := book.Close(); err != nil {
		t.Fatal(err)
	}

	if err := book.Close(); err != nil {
		t.Fatal("Repeated close failed:", err)
	}

	if book, err := OpenAuthorized(
		source,
		info.Size()+1,
		info.ModTime().UnixNano(),
	); err == nil {
		book.Close()
		t.Fatal("Incorrect source identity accepted")
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	if book, err := OpenAuthorized(
		source,
		info.Size(),
		info.ModTime().UnixNano(),
	); err == nil {
		book.Close()
		t.Fatal("Unauthorized library accepted")
	}

	t.Log("Authorized archive extraction passed.")
	t.Log("Source fingerprint validation passed.")
	t.Log("Unauthorized library rejected.")
	t.Log("Archive and filesystem cleanup passed.")
}
