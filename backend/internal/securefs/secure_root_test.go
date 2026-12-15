package securefs

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSecureArchiveRoot(t *testing.T) {
	directory := t.TempDir()

	rootPath := filepath.Join(directory, "library")

	if err := os.Mkdir(rootPath, 0700); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(rootPath, "comic.cbz")
	outside := filepath.Join(directory, "outside.cbz")

	for _, path := range []string{filename, outside} {
		if err := os.WriteFile(
			path, []byte("test archive"), 0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	root, err := OpenSecureArchiveRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	file, err := root.OpenVerified(
		filename,
		info.Size(),
		info.ModTime().UnixNano(),
		info,
	)

	if err != nil {
		t.Fatal(err)
	}

	data, err := io.ReadAll(file)
	file.Close()

	if err != nil || string(data) != "test archive" {
		t.Fatal("Valid file reading failed")
	}

	if file, err := root.OpenVerified(
		outside,
		info.Size(),
		info.ModTime().UnixNano(),
		nil,
	); !errors.Is(err, ErrUnsafeArchivePath) {
		if file != nil {
			file.Close()
		}
		t.Fatal("Outside path accepted:", err)
	}

	if file, err := root.OpenVerified(
		filename,
		info.Size()+1,
		info.ModTime().UnixNano(),
		info,
	); !errors.Is(err, ErrArchiveIdentityChanged) {
		if file != nil {
			file.Close()
		}
		t.Fatal("Wrong file size accepted:", err)
	}

	// Substitute a different file with matching size and mtime.
	replacement := filepath.Join(rootPath, "replacement.cbz")

	if err := os.WriteFile(
		replacement, data, 0600,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.Chtimes(
		replacement, info.ModTime(), info.ModTime(),
	); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(filename); err != nil {
		t.Fatal(err)
	}

	if err := os.Rename(replacement, filename); err != nil {
		t.Fatal(err)
	}

	if file, err := root.OpenVerified(
		filename,
		info.Size(),
		info.ModTime().UnixNano(),
		info,
	); !errors.Is(err, ErrArchiveIdentityChanged) {
		if file != nil {
			file.Close()
		}
		t.Fatal("Substituted archive accepted:", err)
	}

	t.Log("Authorized file opened successfully.")
	t.Log("Outside paths rejected.")
	t.Log("Incorrect file size rejected.")
	t.Log("Archive substitution rejected.")
}

func TestSecureArchiveRootSymlinkEscape(t *testing.T) {
	directory := t.TempDir()
	rootPath := filepath.Join(directory, "library")

	if err := os.Mkdir(rootPath, 0700); err != nil {
		t.Fatal(err)
	}

	outside := filepath.Join(directory, "outside.cbz")

	if err := os.WriteFile(
		outside, []byte("outside"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(rootPath, "escape.cbz")

	if err := os.Symlink("../outside.cbz", link); err != nil {
		t.Skipf("Symlink creation unavailable: %v", err)
	}

	info, err := os.Stat(outside)
	if err != nil {
		t.Fatal(err)
	}

	root, err := OpenSecureArchiveRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	file, err := root.OpenVerified(
		link,
		info.Size(),
		info.ModTime().UnixNano(),
		nil,
	)

	if err == nil {
		file.Close()
		t.Fatal("Symbolic link escaped library root")
	}

	t.Log("Symbolic link escape rejected.")
}
