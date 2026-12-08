package coverqueue

import (
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// TestSourceIdentity verifies that changed archive sizes
// and modification timestamps are rejected.
func TestSourceIdentity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "comic.cbz")
	createTestArchive(t, path)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	job := database.CoverJob{
		Path:     path,
		Size:     info.Size(),
		Modified: info.ModTime().UnixNano(),
	}

	if err := validateSource(job); err != nil {
		t.Fatal(err)
	}

	t.Run("ChangedSize", func(t *testing.T) {
		changed := job
		changed.Size++

		if err := validateSource(changed); err == nil {
			t.Fatal("changed source size was accepted")
		}
	})

	t.Run("ChangedTimestamp", func(t *testing.T) {
		changed := job
		changed.Modified++

		if err := validateSource(changed); err == nil {
			t.Fatal("changed source timestamp was accepted")
		}
	})
}

// TestRejectStaleCoverGeneration verifies that an outdated
// source identity cannot publish a new cached cover.
func TestRejectStaleCoverGeneration(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HERMES_CACHE_DIR", root)

	path := filepath.Join(root, "comic.cbz")
	createTestArchive(t, path)

	job := database.CoverJob{
		BookID:   "stale-cover",
		Path:     path,
		Size:     -1,
		Modified: 0,
	}

	if err := generate(job); err == nil {
		t.Fatal("outdated cover job was accepted")
	}

	destination := thumbnail.CoverPath(
		job.BookID, job.Modified, job.Size,
	)

	if thumbnail.CoverExists(destination) {
		t.Fatal("stale cover was published")
	}
}
