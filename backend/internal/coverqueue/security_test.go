package coverqueue

import (
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// TestCoverJobAuthorization verifies that background jobs
// respect registered library ownership and directory permissions.
func TestCoverJobAuthorization(t *testing.T) {
	db := newWorkerTestDB(t)

	root := t.TempDir()

	// Configure the original library with an authorized root.
	t.Setenv("HERMES_ALLOWED_ROOTS", root)

	if _, err := database.ConfigureLibrary(
		db, "default", "Comics", root, "comics",
	); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(root, "comic.cbz")
	createTestArchive(t, path)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	job := database.CoverJob{
		BookID:   "security-test",
		Path:     path,
		Size:     info.Size(),
		Modified: info.ModTime().UnixNano(),
	}

	_, err = db.Exec(`
INSERT INTO books (
    id, title, path, relative_path, format,
    size, modified, available, library_id
)
VALUES (?, 'Comic', ?, 'comic.cbz', 'cbz',
        ?, ?, 1, 'default')
`, job.BookID, job.Path, job.Size, job.Modified)

	if err != nil {
		t.Fatal(err)
	}

	t.Run("AuthorizedArchive", func(t *testing.T) {
		if _, err := authorizeJob(db, job); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("RevokedPermission", func(t *testing.T) {
		t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

		if _, err := authorizeJob(db, job); err == nil {
			t.Fatal("revoked library was authorized")
		}
	})

	t.Run("MissingAllowlist", func(t *testing.T) {
		t.Setenv("HERMES_ALLOWED_ROOTS", "")

		if _, err := authorizeJob(db, job); err == nil {
			t.Fatal("missing allowlist was accepted")
		}
	})

	t.Run("StaleIdentity", func(t *testing.T) {
		changed := job
		changed.Modified++

		if _, err := authorizeJob(db, changed); err == nil {
			t.Fatal("stale job was authorized")
		}
	})

	t.Run("ChangedPath", func(t *testing.T) {
		changed := job
		changed.Path = filepath.Join(root, "other.cbz")

		if _, err := authorizeJob(db, changed); err == nil {
			t.Fatal("changed path was authorized")
		}
	})

	t.Run("UnknownBook", func(t *testing.T) {
		changed := job
		changed.BookID = "unknown"

		if _, err := authorizeJob(db, changed); err == nil {
			t.Fatal("unknown book was authorized")
		}
	})

	t.Run("UnavailableBook", func(t *testing.T) {
		_, err := db.Exec(`
UPDATE books SET available = 0 WHERE id = ?
`, job.BookID)

		if err != nil {
			t.Fatal(err)
		}

		if _, err := authorizeJob(db, job); err == nil {
			t.Fatal("unavailable book was authorized")
		}
	})
}
