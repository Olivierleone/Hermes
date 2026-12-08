package coverqueue

import (
	"archive/zip"
	"context"
	"database/sql"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// createTestArchive creates a valid CBZ containing
// a single JPEG image for worker integration tests.
func createTestArchive(t *testing.T, path string) {
	t.Helper()

	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	writer := zip.NewWriter(file)

	page, err := writer.Create("001.jpg")
	if err != nil {
		t.Fatal(err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 300, 450))

	if err := jpeg.Encode(page, img, nil); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestGenerateCover verifies that a background worker
// generates a valid cached cover from a comic archive.
func TestGenerateCover(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HERMES_CACHE_DIR", root)
	t.Setenv("HERMES_COVER_DECODER", "native")

	path := filepath.Join(root, "comic.cbz")
	createTestArchive(t, path)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	job := database.CoverJob{
		BookID:   "test-cover",
		Path:     path,
		Modified: info.ModTime().UnixNano(),
		Size:     info.Size(),
	}

	if err := generate(job); err != nil {
		t.Fatal(err)
	}

	destination := thumbnail.CoverPath(
		job.BookID, job.Modified, job.Size,
	)

	file, err := os.Open(destination)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	config, err := jpeg.DecodeConfig(file)
	if err != nil {
		t.Fatal(err)
	}

	if config.Width != 300 || config.Height != 450 {
		t.Fatalf("unexpected dimensions: %+v", config)
	}
}

// TestReuseCachedCover verifies existing covers are reused
// without reopening the original archive.
func TestReuseCachedCover(t *testing.T) {
	t.Setenv("HERMES_CACHE_DIR", t.TempDir())

	job := database.CoverJob{
		BookID:   "cached-cover",
		Path:     "missing.cbz",
		Modified: 200,
		Size:     100,
	}

	destination := thumbnail.CoverPath(
		job.BookID, job.Modified, job.Size,
	)

	if err := os.MkdirAll(
		filepath.Dir(destination), 0755,
	); err != nil {
		t.Fatal(err)
	}

	file, err := os.Create(destination)
	if err != nil {
		t.Fatal(err)
	}

	err = jpeg.Encode(
		file,
		image.NewRGBA(image.Rect(0, 0, 100, 150)),
		nil,
	)

	closeErr := file.Close()

	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}

	if err := generate(job); err != nil {
		t.Fatal(err)
	}
}

// TestMissingArchive verifies generation fails safely
// when the source archive cannot be opened.
func TestMissingArchive(t *testing.T) {
	t.Setenv("HERMES_CACHE_DIR", t.TempDir())

	job := database.CoverJob{
		BookID: "missing-cover",
		Path:   filepath.Join(t.TempDir(), "missing.cbz"),
	}

	if err := generate(job); err == nil {
		t.Fatal("expected missing archive error")
	}
}

// newWorkerTestDB creates an isolated persistent queue.
func newWorkerTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := database.Open(
		filepath.Join(t.TempDir(), "hermes.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	return db
}

// TestWorkerConfiguration verifies invalid worker counts
// fall back to the resource-friendly default.
func TestWorkerConfiguration(t *testing.T) {
	db := newWorkerTestDB(t)

	for _, count := range []int{-1, 0, 9, 100} {
		pool := New(db, count)

		if pool.workers != DefaultWorkers {
			t.Fatalf("invalid worker count: %d", count)
		}
	}

	if New(db, 6).workers != 6 {
		t.Fatal("valid worker count was not preserved")
	}
}

// TestWorkerShutdown verifies idle workers stop
// when their lifecycle context is cancelled.
func TestWorkerShutdown(t *testing.T) {
	db := newWorkerTestDB(t)
	pool := New(db, 2)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})

	go func() {
		pool.Run(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("background workers did not stop")
	}
}
