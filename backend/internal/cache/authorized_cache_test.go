package cache

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/archive"
)

func TestAuthorizedArchiveCache(t *testing.T) {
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

	if _, err := page.Write([]byte("verified page")); err != nil {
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

	size := info.Size()
	modified := info.ModTime().UnixNano()

	c := NewArchiveCache(1)

	t.Cleanup(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, item := range c.entries {
			item.book.Close()
		}
	})

	source := archive.AuthorizedSource{
		Path:      filename,
		RootPath:  directory,
		LibraryID: "library",
	}

	legacy, releaseLegacy, err := c.Acquire(
		"comic", filename, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseLegacy()

	if _, release, err := c.AcquireAuthorized(
		"comic", source, size, modified,
	); err == nil {
		release()
		t.Fatal("Active unrestricted entry reused")
	}

	releaseLegacy()

	book, release, err := c.AcquireAuthorized(
		"comic", source, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	if book == legacy {
		t.Fatal("Unrestricted archive reused")
	}

	if !archive.IsCBZ(book) {
		t.Fatal("Secure wrapper lost CBZ format")
	}

	second, releaseSecond, err := c.AcquireAuthorized(
		"comic", source, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseSecond()

	if second != book {
		t.Fatal("Authorized cache entry not reused")
	}

	stream, err := book.OpenPage(0)
	if err != nil {
		t.Fatal(err)
	}

	data, err := io.ReadAll(stream)
	stream.Close()

	if err != nil || string(data) != "verified page" {
		t.Fatal("Authorized cached page extraction failed")
	}

	different := source
	different.LibraryID = "other-library"

	if _, release, err := c.AcquireAuthorized(
		"comic", different, size, modified,
	); err == nil {
		release()
		t.Fatal("Different authorization reused active cache")
	}

	t.Log("Unrestricted cache reuse prevented.")
	t.Log("Authorized archive reuse verified.")
	t.Log("CBZ format detection preserved.")
	t.Log("Authorized page extraction passed.")
	t.Log("Different library identity rejected.")
}
