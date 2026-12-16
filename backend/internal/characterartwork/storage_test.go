package characterartwork

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

func TestPersistentArtworkService(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "characters.sqlite")
	directory := filepath.Join(root, "artwork")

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
        ) VALUES (
            1,1,'metron',
            'https://static.metron.cloud/fixture.jpg'
        );
    `)

	if err != nil {
		t.Fatal(err)
	}

	data := fixture(t)
	calls := 0

	transport := fixtureTransport(
		func(r *http.Request) (*http.Response, error) {
			calls++

			return &http.Response{
				StatusCode:    200,
				Header:        make(http.Header),
				ContentLength: int64(len(data)),
				Body: io.NopCloser(
					bytes.NewReader(data),
				),
				Request: r,
			}, nil
		},
	)

	cache, err := New(directory)

	if err != nil {
		t.Fatal(err)
	}

	defer cache.Close()

	cache.client.Transport = transport

	ctx := context.Background()
	service := NewService(db, cache)

	pending, err := service.Pending(ctx, 10)

	if err != nil ||
		len(pending) != 1 ||
		pending[0] != 1 {
		t.Fatalf("pending references: %v %v", pending, err)
	}

	first, hit, err := service.Ensure(ctx, 1)

	if err != nil || hit || calls != 1 {
		t.Fatalf("initial fetch: %v", err)
	}

	second, hit, err := service.Ensure(ctx, 1)

	if err != nil ||
		!hit ||
		calls != 1 ||
		first != second {
		t.Fatal("cached artwork was not reused")
	}

	pending, err = service.Pending(ctx, 10)

	if err != nil || len(pending) != 0 {
		t.Fatal("completed artwork still pending")
	}

	var status, verification string

	err = db.QueryRow(`
        SELECT status,verification
        FROM character_references
        WHERE id=1
    `).Scan(&status, &verification)

	if err != nil ||
		status != "ready" ||
		verification != "unverified" {
		t.Fatal("artwork status or verification incorrect")
	}

	// Reopen both persistent storage components.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	cache.Close()

	reopened, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer reopened.Close()

	newCache, err := New(directory)

	if err != nil {
		t.Fatal(err)
	}

	defer newCache.Close()

	newCache.client.Transport = transport

	service = NewService(reopened, newCache)

	restarted, hit, err := service.Ensure(ctx, 1)

	if err != nil ||
		!hit ||
		restarted != first ||
		calls != 1 {
		t.Fatal("restart caused unnecessary download")
	}

	path := filepath.Join(directory, first.Key)

	// Simulate deleted artwork.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	recovered, hit, err := service.Ensure(ctx, 1)

	if err != nil ||
		hit ||
		recovered != first ||
		calls != 2 {
		t.Fatal("missing artwork recovery failed")
	}

	// Simulate corrupted artwork.
	if err := os.WriteFile(
		path, []byte("corrupted"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	recovered, hit, err = service.Ensure(ctx, 1)

	if err != nil ||
		hit ||
		recovered != first ||
		calls != 3 {
		t.Fatal("corrupted artwork recovery failed")
	}

	_, err = reopened.Exec(`
        UPDATE character_references
        SET verification='rejected'
        WHERE id=1
    `)

	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := service.Ensure(ctx, 1); err == nil {
		t.Fatal("rejected artwork accessed")
	}

	if calls != 3 {
		t.Fatal("rejected artwork triggered download")
	}

	t.Log("Initial download and database registration passed.")
	t.Log("Repeated access and restart required no network.")
	t.Log("Missing and corrupted artwork recovered.")
	t.Log("Unverified and rejected reference protections passed.")
}
