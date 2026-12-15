package securefs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifiedArchiveFilesystem(t *testing.T) {
	directory := t.TempDir()

	filename := filepath.Join(directory, "comic.cbr")
	additional := filepath.Join(directory, "comic.r00")

	for _, name := range []string{filename, additional} {
		if err := os.WriteFile(
			name, []byte("archive data"), 0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	root, err := OpenSecureArchiveRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	filesystem, err := NewVerifiedArchiveFilesystem(
		root, filename, info,
	)
	if err != nil {
		t.Fatal(err)
	}

	file, err := filesystem.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()

	if file, err := filesystem.Open(additional); !errors.Is(err, fs.ErrNotExist) {
		if file != nil {
			file.Close()
		}
		t.Fatal("Unauthorized volume accepted:", err)
	}

	replacement := filepath.Join(directory, "replacement.cbr")

	if err := os.WriteFile(
		replacement, []byte("archive data"), 0600,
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

	if file, err := filesystem.Open(filename); !errors.Is(err, ErrArchiveIdentityChanged) {
		if file != nil {
			file.Close()
		}
		t.Fatal("Substituted archive accepted:", err)
	}

	t.Log("Verified archive access passed.")
	t.Log("Unauthorized secondary volume rejected.")
	t.Log("Archive substitution rejected during reopening.")
}
