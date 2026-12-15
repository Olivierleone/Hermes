package archive

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestAuthorizedComicInfo(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("HERMES_ALLOWED_ROOTS", directory)

	filename := filepath.Join(directory, "comic.cbz")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	entry, err := writer.Create("ComicInfo.xml")
	if err != nil {
		t.Fatal(err)
	}

	expected := "<ComicInfo><Title>Test</Title></ComicInfo>"

	if _, err := entry.Write([]byte(expected)); err != nil {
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
		LibraryID: "test-library",
	}

	data, err := ReadAuthorizedComicInfo(
		source,
		info.Size(),
		info.ModTime().UnixNano(),
	)

	if err != nil || string(data) != expected {
		t.Fatalf("Authorized metadata extraction failed: %v", err)
	}

	if _, err := ReadAuthorizedComicInfo(
		source,
		info.Size()+1,
		info.ModTime().UnixNano(),
	); err == nil {
		t.Fatal("Incorrect source identity accepted")
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	if _, err := ReadAuthorizedComicInfo(
		source,
		info.Size(),
		info.ModTime().UnixNano(),
	); err == nil {
		t.Fatal("Unauthorized metadata source accepted")
	}

	t.Log("Authorized XML extraction passed.")
	t.Log("Incorrect source identity rejected.")
	t.Log("Unauthorized metadata source rejected.")
}
