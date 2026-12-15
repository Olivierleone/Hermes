package securefs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApprovedArchiveRoot(t *testing.T) {
	approved := t.TempDir()
	outside := t.TempDir()

	t.Setenv("HERMES_ALLOWED_ROOTS", approved)

	library := filepath.Join(approved, "Comics")

	if err := os.Mkdir(library, 0700); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(library, "comic.cbz")

	if err := os.WriteFile(
		filename, []byte("comic"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	root, err := OpenApprovedArchiveRoot(library)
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
	file.Close()

	if root, err := OpenApprovedArchiveRoot(outside); err == nil {
		root.Close()
		t.Fatal("Unauthorized root accepted")
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", "")

	if root, err := OpenApprovedArchiveRoot(library); err == nil {
		root.Close()
		t.Fatal("Empty allowlist accepted")
	}

	t.Log("Approved nested library opened successfully.")
	t.Log("Unauthorized root rejected.")
	t.Log("Empty allowlist rejected.")
}

func TestApprovedArchiveRootSymlink(t *testing.T) {
	approved := t.TempDir()
	outside := t.TempDir()

	t.Setenv("HERMES_ALLOWED_ROOTS", approved)

	link := filepath.Join(approved, "redirect")

	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("Symlink creation unavailable: %v", err)
	}

	if root, err := OpenApprovedArchiveRoot(link); err == nil {
		root.Close()
		t.Fatal("Library root escaped approved directory")
	}

	t.Log("Library root symlink escape rejected.")
}
