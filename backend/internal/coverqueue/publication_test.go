package coverqueue

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// TestCoverPublicationAuthorization verifies that rejected
// publication leaves neither cached artwork nor staging files.
func TestCoverPublicationAuthorization(t *testing.T) {
	root := t.TempDir()

	t.Setenv("HERMES_CACHE_DIR", root)
	t.Setenv("HERMES_ALLOWED_ROOTS", root)
	t.Setenv("HERMES_COVER_DECODER", "native")

	path := filepath.Join(root, "comic.cbz")
	createTestArchive(t, path)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	job := database.CoverJob{
		BookID:   "authorization-test",
		Path:     path,
		Modified: info.ModTime().UnixNano(),
		Size:     info.Size(),
	}

	rejected := errors.New("authorization revoked")
	checks := 0

	err = generateAuthorizedChecked(
		job,
		archive.AuthorizedSource{
			Path:      path,
			RootPath:  root,
			LibraryID: "test-library",
		},
		func() error {
			checks++
			return rejected
		})

	if !errors.Is(err, rejected) {
		t.Fatalf("expected authorization rejection; got %v", err)
	}

	if checks != 1 {
		t.Fatal("publication authorization was not checked")
	}

	destination := thumbnail.CoverPath(
		job.BookID, job.Modified, job.Size,
	)

	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatalf("rejected cover should not exist: %v", err)
	}

	staging, err := filepath.Glob(
		filepath.Join(filepath.Dir(destination), ".cover-stage-*"),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(staging) != 0 {
		t.Fatal("temporary staging files leaked")
	}
}

// TestAuthorizedCoverPublication verifies successful
// reauthorization allows normal cover publication.
func TestAuthorizedCoverPublication(t *testing.T) {
	root := t.TempDir()

	t.Setenv("HERMES_CACHE_DIR", root)
	t.Setenv("HERMES_ALLOWED_ROOTS", root)
	t.Setenv("HERMES_COVER_DECODER", "native")

	path := filepath.Join(root, "comic.cbz")
	createTestArchive(t, path)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	job := database.CoverJob{
		BookID:   "authorized-cover",
		Path:     path,
		Modified: info.ModTime().UnixNano(),
		Size:     info.Size(),
	}

	checks := 0

	err = generateAuthorizedChecked(
		job,
		archive.AuthorizedSource{
			Path:      path,
			RootPath:  root,
			LibraryID: "test-library",
		},
		func() error {
			checks++
			return nil
		})

	if err != nil {
		t.Fatal(err)
	}

	if checks != 1 {
		t.Fatal("publication authorization was not checked")
	}

	if !thumbnail.CoverExists(thumbnail.CoverPath(
		job.BookID, job.Modified, job.Size,
	)) {
		t.Fatal("authorized cover was not published")
	}
}
