package coverqueue

import (
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// TestVisibleCoverPriority verifies that requested artwork
// moves ahead of ordinary pending background jobs.
func TestVisibleCoverPriority(t *testing.T) {
	db := newSchedulerTestDB(t)

	if _, err := ScheduleLibrary(db, "default"); err != nil {
		t.Fatal(err)
	}

	book, err := database.GetBook(db, "c")
	if err != nil {
		t.Fatal(err)
	}

	state, err := RequestVisibleCover(db, book)
	if err != nil {
		t.Fatal(err)
	}

	if state.Status != "pending" {
		t.Fatalf("unexpected state: %s", state.Status)
	}

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if job.BookID != "c" ||
		job.Priority != VisiblePriority {
		t.Fatalf("incorrect job priority: %+v", job)
	}
}

// TestVisibleCoverDeduplication verifies repeated requests
// do not create duplicate persistent generation jobs.
func TestVisibleCoverDeduplication(t *testing.T) {
	db := newSchedulerTestDB(t)

	book, err := database.GetBook(db, "a")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10; i++ {
		if _, err := RequestVisibleCover(db, book); err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err = db.QueryRow(`
SELECT COUNT(*) FROM cover_jobs WHERE book_id = ?
`, book.ID).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("expected one job; got %d", count)
	}
}

// TestVisibleCachedCover verifies cached artwork is
// immediately reported as ready without creating a job.
func TestVisibleCachedCover(t *testing.T) {
	db := newSchedulerTestDB(t)

	book, err := database.GetBook(db, "a")
	if err != nil {
		t.Fatal(err)
	}

	destination := thumbnail.CoverPath(
		book.ID, book.Modified, book.Size,
	)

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

	state, err := RequestVisibleCover(db, book)
	if err != nil {
		t.Fatal(err)
	}

	if state.Status != "ready" {
		t.Fatalf("expected ready; got %s", state.Status)
	}

	var count int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM cover_jobs",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("cached cover created an unnecessary job")
	}
}

// TestVisibleRunningCover verifies an active generation
// task is reused without interrupting its worker.
func TestVisibleRunningCover(t *testing.T) {
	db := newSchedulerTestDB(t)

	if err := database.EnqueueCoverJob(db, "a", 0); err != nil {
		t.Fatal(err)
	}

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	book, err := database.GetBook(db, "a")
	if err != nil {
		t.Fatal(err)
	}

	state, err := RequestVisibleCover(db, book)
	if err != nil {
		t.Fatal(err)
	}

	if state.Status != "running" {
		t.Fatalf("expected running; got %s", state.Status)
	}

	status, err := database.GetCoverJobStatus(
		db, book.ID, book.Modified, book.Size,
	)

	if err != nil {
		t.Fatal(err)
	}

	if status.Attempts != job.Attempts {
		t.Fatal("active generation attempt changed")
	}
}

// TestVisibleFailedCover verifies browsing does not
// trigger unlimited retries of failed generation tasks.
func TestVisibleFailedCover(t *testing.T) {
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

	book, err := database.GetBook(db, "a")
	if err != nil {
		t.Fatal(err)
	}

	state, err := RequestVisibleCover(db, book)
	if err != nil {
		t.Fatal(err)
	}

	if state.Status != "failed" {
		t.Fatalf("expected failed; got %s", state.Status)
	}
}
