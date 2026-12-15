package archive

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCachedIdentityRejectsSubstitution(t *testing.T) {
	source, size, modified :=
		createComicInfoReuseFixture(
			t, 100, reuseComicInfoXML,
		)

	book, err := OpenAuthorized(
		source, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	if err := ValidateCachedIdentity(book); err != nil {
		t.Fatal(err)
	}

	original, err := os.Stat(source.Path)
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(source.Path)
	if err != nil {
		t.Fatal(err)
	}

	replacement := filepath.Join(
		source.RootPath, "replacement.cbz",
	)

	if err := os.WriteFile(
		replacement, data, 0600,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.Chtimes(
		replacement,
		original.ModTime(),
		original.ModTime(),
	); err != nil {
		t.Fatal(err)
	}

	replacementInfo, err := os.Stat(replacement)
	if err != nil {
		t.Fatal(err)
	}

	if os.SameFile(original, replacementInfo) ||
		replacementInfo.Size() != original.Size() ||
		!replacementInfo.ModTime().Equal(original.ModTime()) {
		t.Fatal("Invalid substitution test fixture")
	}

	// Windows may prevent renaming an open archive.
	oldPath := source.Path + ".original"

	if err := os.Rename(source.Path, oldPath); err != nil {
		t.Skipf("Open archive rename unavailable: %v", err)
	}

	if err := os.Rename(replacement, source.Path); err != nil {
		t.Fatal(err)
	}

	if err := ValidateCachedIdentity(book); err == nil {
		t.Fatal("Same-size archive substitution accepted")
	}

	t.Log("Same-size, same-modification-time substitution rejected.")
}
