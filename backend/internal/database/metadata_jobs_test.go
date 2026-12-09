package database

import (
	"database/sql"
	"errors"
	"testing"
)

// createMetadataQueueTest prepares a registered library
// and an archive eligible for metadata extraction.
func createMetadataQueueTest(
	t *testing.T,
) (*sql.DB, BookMetadata) {
	t.Helper()

	db, metadata := createSeriesContextTestBook(t)

	_, err := db.Exec(`
UPDATE libraries
SET root_path = ?
WHERE id = 'default'
`, t.TempDir())

	if err != nil {
		t.Fatal(err)
	}

	return db, metadata
}

// claimTestMetadataJob schedules and claims an extraction
// task for the initial parser version.
func claimTestMetadataJob(
	t *testing.T,
	db *sql.DB,
) MetadataJob {
	t.Helper()

	if _, err := ScheduleMetadataJobs(db, 1); err != nil {
		t.Fatal(err)
	}

	job, err := ClaimMetadataJob(db, 1)
	if err != nil {
		t.Fatal(err)
	}

	return job
}

// TestMetadataQueueScheduling verifies duplicate scheduling
// does not create additional jobs.
func TestMetadataQueueScheduling(t *testing.T) {
	db, _ := createMetadataQueueTest(t)

	count, err := ScheduleMetadataJobs(db, 1)
	if err != nil || count != 1 {
		t.Fatalf("initial scheduling: %d, %v", count, err)
	}

	count, err = ScheduleMetadataJobs(db, 1)
	if err != nil || count != 0 {
		t.Fatalf("duplicate scheduling: %d, %v", count, err)
	}
}

// TestMetadataQueueRecovery verifies interrupted jobs can
// be reclaimed with a new attempt number.
func TestMetadataQueueRecovery(t *testing.T) {
	db, _ := createMetadataQueueTest(t)

	first := claimTestMetadataJob(t, db)

	if err := RecoverMetadataJobs(db); err != nil {
		t.Fatal(err)
	}

	second, err := ClaimMetadataJob(db, 1)
	if err != nil {
		t.Fatal(err)
	}

	if first.ID != second.ID ||
		second.Attempts != first.Attempts+1 {
		t.Fatal("incorrect recovery state")
	}

	if err := FailMetadataJob(
		db, first, "outdated attempt",
	); err == nil {
		t.Fatal("outdated attempt was accepted")
	}
}

// TestMetadataQueueFailure verifies failed jobs remain
// inactive until explicitly retried.
func TestMetadataQueueFailure(t *testing.T) {
	db, _ := createMetadataQueueTest(t)

	job := claimTestMetadataJob(t, db)

	if err := FailMetadataJob(
		db, job, "test failure",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := ScheduleMetadataJobs(db, 1); err != nil {
		t.Fatal(err)
	}

	_, err := ClaimMetadataJob(db, 1)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("failed job reclaimed: %v", err)
	}

	count, err := RetryFailedMetadataJobs(db, 1)
	if err != nil || count != 1 {
		t.Fatalf("retry failed: %d, %v", count, err)
	}

	retried, err := ClaimMetadataJob(db, 1)
	if err != nil {
		t.Fatal(err)
	}

	if retried.Attempts != job.Attempts+1 {
		t.Fatal("attempt count was not preserved")
	}
}

// TestMetadataQueueParserUpgrade verifies a new parser
// version schedules fresh extraction tasks.
func TestMetadataQueueParserUpgrade(t *testing.T) {
	db, _ := createMetadataQueueTest(t)

	if _, err := ScheduleMetadataJobs(db, 1); err != nil {
		t.Fatal(err)
	}

	count, err := ScheduleMetadataJobs(db, 2)
	if err != nil || count != 1 {
		t.Fatalf("upgrade scheduling: %d, %v", count, err)
	}

	if err := PruneMetadataJobs(db, 2); err != nil {
		t.Fatal(err)
	}

	job, err := ClaimMetadataJob(db, 2)
	if err != nil {
		t.Fatal(err)
	}

	if job.ParserVersion != 2 {
		t.Fatal("incorrect parser version")
	}

	_, err = ClaimMetadataJob(db, 1)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("obsolete job was retained")
	}
}

// TestMetadataQueueCompletion verifies metadata and job
// completion are published in one transaction.
func TestMetadataQueueCompletion(t *testing.T) {
	db, metadata := createMetadataQueueTest(t)

	job := claimTestMetadataJob(t, db)
	context := sampleSeriesContext(metadata.BookID)

	series := SeriesRecord{
		ID:        "queue-series",
		LibraryID: "default",
		Name:      metadata.Series,
	}

	if err := CompleteMetadataJob(
		db, job, metadata, context, &series,
	); err != nil {
		t.Fatal(err)
	}

	var status string

	err := db.QueryRow(`
SELECT status FROM metadata_jobs WHERE id = ?
`, job.ID).Scan(&status)

	if err != nil || status != "completed" {
		t.Fatalf("incorrect completion: %s, %v", status, err)
	}

	if _, err := GetBookMetadata(db, metadata.BookID); err != nil {
		t.Fatal(err)
	}

	if _, err := GetBookSeriesContext(db, metadata.BookID); err != nil {
		t.Fatal(err)
	}

	actual, err := GetBookSeries(db, metadata.BookID)
	if err != nil || actual.ID != series.ID {
		t.Fatalf("incorrect membership: %+v, %v", actual, err)
	}

	count, err := ScheduleMetadataJobs(db, 1)
	if err != nil || count != 0 {
		t.Fatal("completed job was rescheduled")
	}
}

// TestMetadataQueueCompletionRollback verifies failed
// publication cannot leave a job marked completed.
func TestMetadataQueueCompletionRollback(t *testing.T) {
	db, metadata := createMetadataQueueTest(t)

	job := claimTestMetadataJob(t, db)
	context := sampleSeriesContext(metadata.BookID)

	invalid := SeriesRecord{
		ID:        "invalid-series",
		LibraryID: "wrong-library",
		Name:      metadata.Series,
	}

	if err := CompleteMetadataJob(
		db, job, metadata, context, &invalid,
	); err == nil {
		t.Fatal("invalid publication was accepted")
	}

	var status string

	err := db.QueryRow(`
SELECT status FROM metadata_jobs WHERE id = ?
`, job.ID).Scan(&status)

	if err != nil || status != "running" {
		t.Fatalf("job rollback failed: %s, %v", status, err)
	}

	_, err = GetBookMetadata(db, metadata.BookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("partial metadata was persisted")
	}
}

// TestMetadataQueueStaleCompletion verifies changed source
// archives cannot receive outdated extraction results.
func TestMetadataQueueStaleCompletion(t *testing.T) {
	db, metadata := createMetadataQueueTest(t)

	job := claimTestMetadataJob(t, db)
	context := sampleSeriesContext(metadata.BookID)

	_, err := db.Exec(`
UPDATE books SET modified = modified + 1
WHERE id = ?
`, metadata.BookID)

	if err != nil {
		t.Fatal(err)
	}

	if err := CompleteMetadataJob(
		db, job, metadata, context, nil,
	); err == nil {
		t.Fatal("stale extraction was accepted")
	}

	count, err := ScheduleMetadataJobs(db, 1)
	if err != nil || count != 1 {
		t.Fatalf("refresh scheduling: %d, %v", count, err)
	}
}

// TestMetadataQueueReconciliation verifies completed jobs
// remain unchanged until their extracted context is lost.
func TestMetadataQueueReconciliation(t *testing.T) {
	db, metadata := createMetadataQueueTest(t)
	job := claimTestMetadataJob(t, db)
	context := sampleSeriesContext(metadata.BookID)

	if err := CompleteMetadataJob(
		db, job, metadata, context, nil,
	); err != nil {
		t.Fatal(err)
	}

	count, err := ReconcileMetadataJobs(db, 1)
	if err != nil || count != 0 {
		t.Fatalf("valid metadata reopened: %d, %v", count, err)
	}

	_, err = db.Exec(`
DELETE FROM book_series_context
WHERE book_id = ?
`, metadata.BookID)

	if err != nil {
		t.Fatal(err)
	}

	count, err = ReconcileMetadataJobs(db, 1)
	if err != nil || count != 1 {
		t.Fatalf("missing context not repaired: %d, %v", count, err)
	}

	reclaimed, err := ClaimMetadataJob(db, 1)
	if err != nil {
		t.Fatal(err)
	}

	if reclaimed.ID != job.ID ||
		reclaimed.Attempts != job.Attempts+1 {
		t.Fatal("incorrect repaired job state")
	}
}
