package coverqueue

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// newSchedulerTestDB creates an isolated library containing
// three available comic archives.
func newSchedulerTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db := newWorkerTestDB(t)

	t.Setenv("HERMES_CACHE_DIR", t.TempDir())

	for _, id := range []string{"a", "b", "c"} {
		_, err := db.Exec(`
INSERT INTO books (
    id, title, path, relative_path, format,
    size, modified, available, library_id
)
VALUES (?, ?, ?, ?, 'cbz', 100, 200, 1, 'default')
`, id, id, id+".cbz", id+".cbz")

		if err != nil {
			t.Fatal(err)
		}
	}

	return db
}

// TestScheduleMissingCovers verifies that uncached books
// receive persistent generation jobs.
func TestScheduleMissingCovers(t *testing.T) {
	db := newSchedulerTestDB(t)

	result, err := ScheduleLibrary(db, "default")
	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 3 ||
		result.Missing != 3 ||
		result.Queued != 3 ||
		result.Cached != 0 {
		t.Fatalf("unexpected scheduling result: %+v", result)
	}
}

// TestScheduleDeduplication verifies that repeated library
// scheduling does not create duplicate jobs.
func TestScheduleDeduplication(t *testing.T) {
	db := newSchedulerTestDB(t)

	if _, err := ScheduleLibrary(db, "default"); err != nil {
		t.Fatal(err)
	}

	result, err := ScheduleLibrary(db, "default")
	if err != nil {
		t.Fatal(err)
	}

	if result.Queued != 0 || result.Missing != 3 {
		t.Fatalf("unexpected duplicate scheduling: %+v", result)
	}
}

// TestSchedulePreservesCachedCover verifies that existing
// nonempty cache entries are excluded from generation.
func TestSchedulePreservesCachedCover(t *testing.T) {
	db := newSchedulerTestDB(t)

	destination := thumbnail.CoverPath("a", 200, 100)

	if err := os.MkdirAll(
		filepath.Dir(destination), 0755,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		destination, []byte("cached"), 0644,
	); err != nil {
		t.Fatal(err)
	}

	result, err := ScheduleLibrary(db, "default")
	if err != nil {
		t.Fatal(err)
	}

	if result.Cached != 1 ||
		result.Queued != 2 ||
		result.Missing != 2 {
		t.Fatalf("unexpected cache result: %+v", result)
	}
}

// TestScheduleRestoresMissingCompletedCover verifies that
// completed jobs are reopened if their cache files disappear.
func TestScheduleRestoresMissingCompletedCover(t *testing.T) {
	db := newSchedulerTestDB(t)

	if err := database.EnqueueCoverJob(db, "a", 0); err != nil {
		t.Fatal(err)
	}

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if err := database.CompleteCoverJob(
		db, job.ID, job.Attempts,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := ScheduleLibrary(db, "default"); err != nil {
		t.Fatal(err)
	}

	var status string

	err = db.QueryRow(`
SELECT status FROM cover_jobs WHERE id = ?
`, job.ID).Scan(&status)

	if err != nil {
		t.Fatal(err)
	}

	if status != "pending" {
		t.Fatalf("expected pending job; got %s", status)
	}
}

// TestSchedulePreservesFailedJobs verifies that ordinary
// scheduling does not repeatedly retry failed archives.
func TestSchedulePreservesFailedJobs(t *testing.T) {
	db := newSchedulerTestDB(t)

	if err := database.EnqueueCoverJob(db, "a", 0); err != nil {
		t.Fatal(err)
	}

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if err := database.FailCoverJob(
		db, job.ID, job.Attempts, "invalid archive",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := ScheduleLibrary(db, "default"); err != nil {
		t.Fatal(err)
	}

	var status string

	err = db.QueryRow(`
SELECT status FROM cover_jobs WHERE id = ?
`, job.ID).Scan(&status)

	if err != nil {
		t.Fatal(err)
	}

	if status != "failed" {
		t.Fatalf("failed job changed to %s", status)
	}
}

// TestScheduleUnknownLibrary verifies that an unmatched
// library filter cannot accidentally schedule all books.
func TestScheduleUnknownLibrary(t *testing.T) {
	db := newSchedulerTestDB(t)

	result, err := ScheduleLibrary(db, "unknown")
	if err != nil {
		t.Fatal(err)
	}

	if result.Total != 0 || result.Queued != 0 {
		t.Fatalf("unexpected scheduling: %+v", result)
	}

	_, err = database.ClaimCoverJob(db)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected empty queue; got %v", err)
	}
}
