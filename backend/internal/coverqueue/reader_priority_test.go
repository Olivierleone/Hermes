package coverqueue

import (
	"context"
	"testing"
	"time"

	"hermes/internal/activity"
	"hermes/internal/database"
)

// TestWorkerRespectsReaderPriority verifies that background
// workers defer claiming jobs during interactive reading
// and resume generation after reader activity subsides.
func TestWorkerRespectsReaderPriority(t *testing.T) {
	db := newSchedulerTestDB(t)

	if err := database.EnqueueCoverJob(db, "a", 0); err != nil {
		t.Fatal(err)
	}

	finish := activity.Reader.Begin()
	defer finish()

	ctx, cancel := context.WithCancel(context.Background())

	pool := New(db, 1)
	done := make(chan struct{})

	go func() {
		defer close(done)
		pool.Run(ctx)
	}()

	defer func() {
		cancel()
		<-done
	}()

	// Allow multiple worker polling opportunities while reading.
	time.Sleep(2 * PollInterval)

	var status string
	var attempts int

	err := db.QueryRow(`
SELECT status, attempts
FROM cover_jobs
WHERE book_id = 'a'
`).Scan(&status, &attempts)

	if err != nil {
		t.Fatal(err)
	}

	if status != "pending" || attempts != 0 {
		t.Fatal("worker claimed a job during reader activity")
	}

	// Release reader priority and allow the cooldown to expire.
	finish()

	deadline := time.Now().Add(
		activity.ReaderCooldown + 5*time.Second,
	)

	for time.Now().Before(deadline) {
		err := db.QueryRow(`
SELECT status, attempts
FROM cover_jobs
WHERE book_id = 'a'
`).Scan(&status, &attempts)

		if err != nil {
			t.Fatal(err)
		}

		if attempts > 0 {
			return
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatal("background worker did not resume after reading")
}
