package metadataqueue

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/activity"
	"hermes/internal/database"
)

func rarWorkerIdle(t *testing.T) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for activity.Reader.Busy() {
		if time.Now().After(deadline) {
			t.Fatal("reader activity did not settle")
		}

		time.Sleep(20 * time.Millisecond)
	}
}

// The synthetic archive intentionally fails RAR decoding.
// This exercises discovery, authorization and retry behavior
// without requiring a personal comic archive.
func rarWorkerFixture(t *testing.T) (*Worker, string, string) {
	t.Helper()

	rarWorkerIdle(t)

	db, id := createWorkerFixture(t)

	book, err := database.GetBook(db, id)
	if err != nil {
		t.Fatal(err)
	}

	filename := book.Path + ".cbr"

	if err := os.WriteFile(
		filename, []byte("invalid synthetic RAR"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	root := os.Getenv("HERMES_ALLOWED_ROOTS")

	relative, err := filepath.Rel(root, filename)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
UPDATE books
SET path = ?,
    relative_path = ?,
    format = 'cbr',
    size = ?,
    modified = ?,
    available = 1
WHERE id = ?
`, filename,
		filepath.ToSlash(relative),
		info.Size(),
		info.ModTime().UnixNano(),
		id,
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Setenv(
		"HERMES_RAR_INDEX_DIR",
		filepath.Join(t.TempDir(), "indexes"),
	)

	return New(db), id, filename
}

func TestRARWorkerDiscoversMissingIndex(t *testing.T) {
	worker, id, _ := rarWorkerFixture(t)

	worker.indexMissingRARArchives(context.Background())

	attempt, ok := worker.rarIndexAttempts[id]

	if !ok {
		t.Fatal("Missing index was not attempted")
	}

	if !attempt.retryAfter.After(time.Now()) {
		t.Fatal("Retry cooldown missing")
	}

	if worker.rarIndexCursor != id {
		t.Fatal("Discovery cursor did not advance")
	}
}

func TestRARWorkerRetryCooldown(t *testing.T) {
	worker, id, _ := rarWorkerFixture(t)

	ctx := context.Background()

	worker.indexMissingRARArchives(ctx)

	first, ok := worker.rarIndexAttempts[id]

	if !ok {
		t.Fatal("Initial attempt missing")
	}

	worker.rarIndexCursor = ""

	worker.indexMissingRARArchives(ctx)

	second := worker.rarIndexAttempts[id]

	if !first.retryAfter.Equal(second.retryAfter) {
		t.Fatal("Archive retried during cooldown")
	}
}

func TestRARWorkerChangedArchiveRetries(t *testing.T) {
	worker, id, filename := rarWorkerFixture(t)

	ctx := context.Background()

	worker.indexMissingRARArchives(ctx)

	first, ok := worker.rarIndexAttempts[id]

	if !ok {
		t.Fatal("Initial attempt missing")
	}

	if err := os.WriteFile(
		filename,
		[]byte("changed synthetic archive with new size"),
		0600,
	); err != nil {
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

	worker.rarIndexCursor = ""

	worker.indexMissingRARArchives(ctx)

	second, ok := worker.rarIndexAttempts[id]

	if !ok || second.size == first.size {
		t.Fatal("Changed archive was not retried")
	}
}

func TestRARWorkerReaderPriority(t *testing.T) {
	worker, _, _ := rarWorkerFixture(t)

	release := activity.Reader.Begin()
	defer release()

	worker.indexMissingRARArchives(context.Background())

	if len(worker.rarIndexAttempts) != 0 ||
		worker.rarIndexCursor != "" {
		t.Fatal("Indexing started during active reading")
	}
}

func TestRARWorkerCoverCoordination(t *testing.T) {
	worker, _, _ := rarWorkerFixture(t)

	if !activity.Background.TryBeginCover() {
		t.Fatal("Unable to reserve cover activity")
	}

	defer activity.Background.EndCover()

	worker.indexMissingRARArchives(context.Background())

	if len(worker.rarIndexAttempts) != 0 ||
		worker.rarIndexCursor != "" {
		t.Fatal("Indexing interfered with cover generation")
	}
}

func TestRARWorkerCancellation(t *testing.T) {
	worker, _, _ := rarWorkerFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	worker.indexMissingRARArchives(ctx)

	if len(worker.rarIndexAttempts) != 0 ||
		worker.rarIndexCursor != "" {
		t.Fatal("Cancelled indexing processed archives")
	}
}

func TestRARWorkerUnauthorizedArchive(t *testing.T) {
	worker, _, _ := rarWorkerFixture(t)

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	worker.indexMissingRARArchives(context.Background())

	if len(worker.rarIndexAttempts) != 0 {
		t.Fatal("Unauthorized archive reached decoder")
	}
}

func TestRARWorkerDisabled(t *testing.T) {
	worker, _, _ := rarWorkerFixture(t)

	t.Setenv("HERMES_RAR_INDEX_DIR", "")

	worker.indexMissingRARArchives(context.Background())

	if len(worker.rarIndexAttempts) != 0 ||
		worker.rarIndexCursor != "" {
		t.Fatal("Disabled indexing processed archives")
	}
}

func TestRARWorkerIgnoresCBZ(t *testing.T) {
	worker, id, _ := rarWorkerFixture(t)

	_, err := worker.db.Exec(`
UPDATE books SET format = 'cbz' WHERE id = ?
`, id)

	if err != nil {
		t.Fatal(err)
	}

	worker.indexMissingRARArchives(context.Background())

	if len(worker.rarIndexAttempts) != 0 {
		t.Fatal("CBZ incorrectly passed to RAR indexer")
	}
}

func TestRARWorkerIgnoresUnavailable(t *testing.T) {
	worker, id, _ := rarWorkerFixture(t)

	_, err := worker.db.Exec(`
UPDATE books SET available = 0 WHERE id = ?
`, id)

	if err != nil {
		t.Fatal(err)
	}

	worker.indexMissingRARArchives(context.Background())

	if len(worker.rarIndexAttempts) != 0 {
		t.Fatal("Unavailable archive reached decoder")
	}
}

func TestRARWorkerCursorWraps(t *testing.T) {
	worker, id, _ := rarWorkerFixture(t)

	ctx := context.Background()

	worker.rarIndexCursor = id

	worker.indexMissingRARArchives(ctx)

	if worker.rarIndexCursor != "" {
		t.Fatal("Discovery cursor did not wrap")
	}
}
