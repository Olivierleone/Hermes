package characterartwork

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/database"
)

func TestArtworkWorker(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	filename := filepath.Join(root, "worker.sqlite")

	db, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	_, err = db.Exec(`
        INSERT INTO characters (
            id,provider,external_id,name
        ) VALUES (
            1,'metron','145','Spider-Man'
        );

        INSERT INTO character_references (
            id,character_id,source,source_url
        ) VALUES
        (1,1,'metron',
         'https://static.metron.cloud/a.jpg'),
        (2,1,'metron',
         'https://static.metron.cloud/b.jpg');
    `)

	if err != nil {
		t.Fatal(err)
	}

	cache, err := New(filepath.Join(root, "artwork"))

	if err != nil {
		t.Fatal(err)
	}

	defer cache.Close()

	data := fixture(t)
	calls := 0
	fail := true
	busy := true

	cache.client.Transport = fixtureTransport(
		func(r *http.Request) (*http.Response, error) {
			calls++

			if fail && r.URL.Path == "/b.jpg" {
				return &http.Response{
					StatusCode: 503,
					Header:     make(http.Header),
					Body:       io.NopCloser(bytes.NewReader(nil)),
					Request:    r,
				}, nil
			}

			return &http.Response{
				StatusCode:    200,
				Header:        make(http.Header),
				ContentLength: int64(len(data)),
				Body:          io.NopCloser(bytes.NewReader(data)),
				Request:       r,
			}, nil
		},
	)

	config := WorkerConfig{
		BatchSize:  10,
		ReaderBusy: func() bool { return busy },
	}

	worker, err := NewWorker(
		ctx, NewService(db, cache), config,
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := worker.RunBatch(ctx)

	if err != nil || !result.ReaderPaused || calls != 0 {
		t.Fatal("reader priority failed")
	}

	busy = false

	result, err = worker.RunBatch(ctx)

	if err != nil ||
		result.Processed != 2 ||
		result.Downloaded != 1 ||
		result.Failed != 1 ||
		calls != 2 {
		t.Fatalf("unexpected batch: %+v %v", result, err)
	}

	var attempts int
	var next int64

	err = db.QueryRow(`
        SELECT attempts,next_attempt_at
        FROM character_artwork_retries
        WHERE reference_id=2
    `).Scan(&attempts, &next)

	if err != nil ||
		attempts != 1 ||
		next <= time.Now().Unix() {
		t.Fatal("persistent retry not scheduled")
	}

	result, err = worker.RunBatch(ctx)

	if err != nil || result.Processed != 0 || calls != 2 {
		t.Fatal("retry backoff ignored")
	}

	// Verify retry state survives a database restart.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer reopened.Close()

	worker, err = NewWorker(
		ctx, NewService(reopened, cache), config,
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err = worker.RunBatch(ctx)

	if err != nil || result.Processed != 0 || calls != 2 {
		t.Fatal("restart bypassed retry delay")
	}

	_, err = reopened.Exec(`
        UPDATE character_artwork_retries
        SET next_attempt_at=0
        WHERE reference_id=2
    `)

	if err != nil {
		t.Fatal(err)
	}

	fail = false

	result, err = worker.RunBatch(ctx)

	if err != nil ||
		result.Downloaded != 1 ||
		calls != 3 {
		t.Fatal("scheduled retry failed")
	}

	var remaining int

	err = reopened.QueryRow(`
        SELECT COUNT(*)
        FROM character_artwork_retries
    `).Scan(&remaining)

	if err != nil || remaining != 0 {
		t.Fatal("successful retry was not cleared")
	}

	entries, err := worker.DiskUsage()

	if err != nil || entries <= 0 {
		t.Fatal("disk accounting failed")
	}

	// Both URLs contain identical bytes.
	var uniqueKeys int

	err = reopened.QueryRow(`
        SELECT COUNT(DISTINCT cache_key)
        FROM character_references
        WHERE status='ready'
    `).Scan(&uniqueKeys)

	if err != nil || uniqueKeys != 1 {
		t.Fatal("content deduplication failed")
	}

	_, err = reopened.Exec(`
        INSERT INTO character_references (
            id,character_id,source,source_url
        ) VALUES (
            3,1,'metron',
            'https://static.metron.cloud/c.jpg'
        )
    `)

	if err != nil {
		t.Fatal(err)
	}

	limited, err := NewWorker(
		ctx, NewService(reopened, cache),
		WorkerConfig{
			StorageBudget: MaxImageBytes,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err = limited.RunBatch(ctx)

	if err != nil ||
		!result.BudgetReached ||
		calls != 3 {
		t.Fatal("storage budget ignored")
	}

	t.Log("Reader priority and bounded batches passed.")
	t.Log("Retry delay and restart persistence passed.")
	t.Log("Successful retry cleanup passed.")
	t.Log("Content deduplication and storage budget passed.")
}
