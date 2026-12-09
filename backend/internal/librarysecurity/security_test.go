package librarysecurity

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAllowedLibraryRoot verifies permitted library
// directories are accepted while unrelated roots are rejected.
func TestAllowedLibraryRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	t.Setenv("HERMES_ALLOWED_ROOTS", root)

	inside := filepath.Join(root, "Comics")

	if err := os.MkdirAll(inside, 0755); err != nil {
		t.Fatal(err)
	}

	if _, err := ValidateAllowedRoot(inside); err != nil {
		t.Fatal(err)
	}

	if _, err := ValidateAllowedRoot(outside); err == nil {
		t.Fatal("unauthorized directory was accepted")
	}
}

// TestEmptyAllowedRoots verifies library authorization
// denies access when no permitted directories are configured.
func TestEmptyAllowedRoots(t *testing.T) {
	t.Setenv("HERMES_ALLOWED_ROOTS", "")

	if _, err := ValidateAllowedRoot(t.TempDir()); err == nil {
		t.Fatal("empty allowlist incorrectly permitted access")
	}
}

// TestDirectoryContainment verifies similarly named
// neighboring directories cannot bypass containment.
func TestDirectoryContainment(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Comics")

	inside := filepath.Join(root, "Batman")
	outside := root + "-Private"

	if !DirectoryContains(root, inside) {
		t.Fatal("valid child directory was rejected")
	}

	if DirectoryContains(root, outside) {
		t.Fatal("neighboring directory was incorrectly accepted")
	}

	if !DirectoryContains(root, root) {
		t.Fatal("root directory was rejected")
	}
}

// TestAllowedRootSymlinkEscape verifies symbolic links
// cannot redirect library access outside permitted roots.
func TestAllowedRootSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	t.Setenv("HERMES_ALLOWED_ROOTS", root)

	link := filepath.Join(root, "redirect")

	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symbolic links unavailable: %v", err)
	}

	if _, err := ValidateAllowedRoot(link); err == nil {
		t.Fatal("symlink escape was accepted")
	}
}

// TestValidateArchiveSource verifies source identity
// must match the expected size and modification time.
func TestValidateArchiveSource(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "test.cbz")

	if err := os.WriteFile(
		filename, []byte("archive data"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	modified := info.ModTime().UnixNano()
	size := info.Size()

	if err := ValidateArchiveSource(
		filename, modified, size,
	); err != nil {
		t.Fatal(err)
	}

	if err := ValidateArchiveSource(
		filename, modified, size+1,
	); err == nil {
		t.Fatal("incorrect archive size was accepted")
	}

	if err := ValidateArchiveSource(
		filename, modified+1, size,
	); err == nil {
		t.Fatal("incorrect modification time was accepted")
	}
}

// TestValidateArchiveMissing verifies missing files
// cannot be treated as valid archive sources.
func TestValidateArchiveMissing(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.cbz")

	if err := ValidateArchiveSource(
		filename, 0, 0,
	); err == nil {
		t.Fatal("missing archive was accepted")
	}
}

// TestValidateArchiveDirectory verifies directories
// cannot be processed as regular archive files.
func TestValidateArchiveDirectory(t *testing.T) {
	directory := t.TempDir()

	info, err := os.Stat(directory)
	if err != nil {
		t.Fatal(err)
	}

	if err := ValidateArchiveSource(
		directory,
		info.ModTime().UnixNano(),
		info.Size(),
	); err == nil {
		t.Fatal("directory was accepted as an archive")
	}
}
