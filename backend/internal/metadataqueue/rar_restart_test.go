package metadataqueue

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"testing"
	"time"

	"hermes/internal/archive"
)

func TestRARWorkerPersistentRestart(t *testing.T) {
	worker, id, filename := rarWorkerFixture(t)
	ctx := context.Background()

	worker.indexMissingRARArchives(ctx)

	if !archive.RARRetryDeferred(
		filename, time.Now(),
	) {
		t.Fatal("Persistent retry record missing")
	}

	restarted := New(worker.db)

	restarted.indexMissingRARArchives(ctx)

	if len(restarted.rarIndexAttempts) != 0 {
		t.Fatal("Restarted worker ignored persistent cooldown")
	}

	if restarted.rarIndexCursor != id {
		t.Fatal("Restarted worker did not advance cursor")
	}
}

func TestRARWorkerPersistentSourceChange(t *testing.T) {
	worker, id, filename := rarWorkerFixture(t)
	ctx := context.Background()

	worker.indexMissingRARArchives(ctx)

	if !archive.RARRetryDeferred(
		filename, time.Now(),
	) {
		t.Fatal("Initial retry record missing")
	}

	err := os.WriteFile(
		filename,
		[]byte("replacement archive with different size"),
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	_, err = worker.db.Exec(`
UPDATE books
SET size = ?, modified = ?
WHERE id = ?
`, info.Size(), info.ModTime().UnixNano(), id)

	if err != nil {
		t.Fatal(err)
	}

	if archive.RARRetryDeferred(
		filename, time.Now(),
	) {
		t.Fatal("Old retry record affected new source")
	}

	restarted := New(worker.db)

	restarted.indexMissingRARArchives(ctx)

	if _, ok := restarted.rarIndexAttempts[id]; !ok {
		t.Fatal("Changed source was not retried")
	}

	if !archive.RARRetryDeferred(
		filename, time.Now(),
	) {
		t.Fatal("New retry record missing")
	}
}

func TestRARWorkerMislabeledZIP(t *testing.T) {
	worker, id, filename := rarWorkerFixture(t)

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	entry, err := writer.Create("001.jpg")
	if err != nil {
		file.Close()
		t.Fatal(err)
	}

	expected := "original test page bytes"

	if _, err := io.WriteString(entry, expected); err != nil {
		file.Close()
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		file.Close()
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	_, err = worker.db.Exec(`
UPDATE books
SET size = ?, modified = ?
WHERE id = ?
`, info.Size(), info.ModTime().UnixNano(), id)

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	worker.indexMissingRARArchives(ctx)

	if archive.RARIndexPresent(filename) {
		t.Fatal("ZIP incorrectly received a RAR index")
	}

	if !archive.RARRetryDeferred(
		filename, time.Now().Add(365*24*time.Hour),
	) {
		t.Fatal("ZIP exclusion was not persisted")
	}

	restarted := New(worker.db)

	restarted.indexMissingRARArchives(ctx)

	if len(restarted.rarIndexAttempts) != 0 {
		t.Fatal("Restarted worker retried mislabeled ZIP")
	}

	book, err := archive.Open(filename)

	if err != nil {
		t.Fatal("Retry record blocked normal reading:", err)
	}

	defer book.Close()

	if book.PageCount() != 1 {
		t.Fatal("Unexpected ZIP page count")
	}

	stream, err := book.OpenPage(0)
	if err != nil {
		t.Fatal(err)
	}

	defer stream.Close()

	data, err := io.ReadAll(stream)

	if err != nil {
		t.Fatal(err)
	}

	if string(data) != expected {
		t.Fatal("Original page bytes changed")
	}
}

func TestRARWorkerPersistentExpiredRetry(t *testing.T) {
	worker, id, filename := rarWorkerFixture(t)

	err := archive.SaveRARRetry(
		filename,
		archive.RARRetryTemporary,
		time.Now().Add(-2*time.Hour),
	)

	if err != nil {
		t.Fatal(err)
	}

	worker.indexMissingRARArchives(
		context.Background(),
	)

	if _, ok := worker.rarIndexAttempts[id]; !ok {
		t.Fatal("Expired retry was not reconsidered")
	}

	if !archive.RARRetryDeferred(
		filename, time.Now(),
	) {
		t.Fatal("Retry cooldown was not renewed")
	}
}
