package database

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestOmnibusDiscoveryLargeLibrary(t *testing.T) {
	started := time.Now()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "large-library.db")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()

	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
INSERT INTO books(
    id,title,path,relative_path,format,
    size,modified,page_count,available,library_id
)
VALUES(?,?,?,?,'cbz',1000000,1,?,1,'default')
`)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10000; i++ {
		id := fmt.Sprintf("book-%05d", i)
		title := fmt.Sprintf("Comic %d", i)
		pages := 32

		if i%10 == 0 {
			title = fmt.Sprintf("Omnibus %d", i)
			pages = 900
		}

		if _, err := stmt.Exec(
			id, title, id+".cbz", id+".cbz", pages,
		); err != nil {
			stmt.Close()
			t.Fatal(err)
		}
	}

	stmt.Close()

	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	t.Logf("Created 10,000 books in %s",
		time.Since(started))

	discoveryStarted := time.Now()
	cursor := ""
	discovered := make(map[string]bool)
	batches := 0

	for {
		ids, err := DiscoverOmnibusBooks(
			ctx, db, cursor, 8,
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(ids) == 0 {
			break
		}

		if len(ids) > 8 {
			t.Fatal("Discovery batch exceeded limit")
		}

		batches++

		for _, id := range ids {
			if discovered[id] {
				t.Fatalf("Duplicate discovery: %s", id)
			}

			discovered[id] = true
			cursor = id
		}
	}

	if len(discovered) != 1000 {
		t.Fatalf("Expected 1000 omnibuses, got %d",
			len(discovered))
	}

	t.Logf(
		"Discovered %d omnibuses in %d batches, %s",
		len(discovered), batches,
		time.Since(discoveryStarted),
	)

	schedulingStarted := time.Now()
	processed := 0
	peakQueued := 0

	for id := range discovered {
		if err := ScheduleOmnibusAnalysis(
			ctx, db, id, "source-v1", "detector-v1",
		); err != nil {
			t.Fatal(err)
		}

		processed++

		queued, err := CountQueuedOmnibusJobs(ctx, db)
		if err != nil {
			t.Fatal(err)
		}

		if queued > peakQueued {
			peakQueued = queued
		}

		// Simulate completion without decoding archives.
		if queued >= 32 || processed == len(discovered) {
			for i := 0; i < queued; i++ {
				job, err := ClaimOmnibusAnalysis(ctx, db)
				if err != nil {
					t.Fatal(err)
				}

				if err := PublishOmnibusAnalysis(
					ctx, db, job, "complete",
					[]byte(`{"complete":true}`),
					[]byte(`{"candidates":[]}`),
				); err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	t.Logf(
		"Simulated scheduling and completion: %s",
		time.Since(schedulingStarted),
	)

	if peakQueued > 32 {
		t.Fatalf("Backlog exceeded: %d", peakQueued)
	}

	// Check unchanged archives are not reset.
	for id := range discovered {
		if err := ScheduleOmnibusAnalysis(
			ctx, db, id, "source-v1", "detector-v1",
		); err != nil {
			t.Fatal(err)
		}

		job, err := GetOmnibusAnalysis(ctx, db, id)

		if err != nil || job.Status != "complete" {
			t.Fatalf("Unchanged archive reset: %s", id)
		}
	}

	queued, err := CountQueuedOmnibusJobs(ctx, db)
	if err != nil || queued != 0 {
		t.Fatalf("Unexpected remaining backlog: %d %v",
			queued, err)
	}

	// Restart the database and verify persisted results.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}

	var completed int

	if err := db.QueryRow(`
SELECT count(*)
FROM omnibus_analysis_jobs
WHERE status='complete'
`).Scan(&completed); err != nil {
		t.Fatal(err)
	}

	if completed != 1000 {
		t.Fatalf("Expected 1000 persisted results: %d",
			completed)
	}

	// Simulate a changed source fingerprint.
	if err := ScheduleOmnibusAnalysis(
		ctx, db, "book-00000",
		"source-v2", "detector-v1",
	); err != nil {
		t.Fatal(err)
	}

	job, err := GetOmnibusAnalysis(
		ctx, db, "book-00000",
	)

	if err != nil ||
		job.Status != "pending" ||
		job.Fingerprint != "source-v2" {
		t.Fatal("Changed fingerprint not rescheduled", err)
	}

	queued, err = CountQueuedOmnibusJobs(ctx, db)

	if err != nil || queued != 1 {
		t.Fatalf("Expected only one changed job: %d %v",
			queued, err)
	}

	t.Logf("Library books: 10000")
	t.Logf("Omnibuses discovered: 1000")
	t.Logf("Regular comics excluded: 9000")
	t.Logf("Peak simulated backlog: %d", peakQueued)
	t.Logf("Unchanged completed records retained: 1000")
	t.Logf("Persisted results after restart: %d", completed)
	t.Logf("Changed fingerprints rescheduled: 1")
	t.Logf("Total test elapsed: %s", time.Since(started))
}
