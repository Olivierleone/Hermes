package coverqueue

import (
	"testing"

	"hermes/internal/database"
)

// TestRetryFailedCover verifies that failed jobs can be
// manually retried while preserving their attempt history.
func TestRetryFailedCover(t *testing.T) {
	db := newSchedulerTestDB(t)

	if err := database.EnqueueCoverJob(db, "a", 0); err != nil {
		t.Fatal(err)
	}

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if err := database.FailCoverJob(
		db, job.ID, job.Attempts, "test failure",
	); err != nil {
		t.Fatal(err)
	}

	count, err := database.RetryFailedCoverJobs(db)
	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("expected one retry; got %d", count)
	}

	retried, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if retried.ID != job.ID ||
		retried.Attempts != job.Attempts+1 {
		t.Fatal("retry did not preserve job identity")
	}
}

// TestRetryPreservesCompletedJobs verifies successful
// generation tasks are never unnecessarily retried.
func TestRetryPreservesCompletedJobs(t *testing.T) {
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

	count, err := database.RetryFailedCoverJobs(db)
	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("completed job was retried")
	}
}

// TestRetryRejectsStaleJobs verifies obsolete archive
// identities are excluded from manual retries.
func TestRetryRejectsStaleJobs(t *testing.T) {
	db := newSchedulerTestDB(t)

	if err := database.EnqueueCoverJob(db, "a", 0); err != nil {
		t.Fatal(err)
	}

	job, err := database.ClaimCoverJob(db)
	if err != nil {
		t.Fatal(err)
	}

	if err := database.FailCoverJob(
		db, job.ID, job.Attempts, "test failure",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
UPDATE books SET modified = modified + 1
WHERE id = 'a'
`); err != nil {
		t.Fatal(err)
	}

	count, err := database.RetryFailedCoverJobs(db)
	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("obsolete generation job was retried")
	}
}
