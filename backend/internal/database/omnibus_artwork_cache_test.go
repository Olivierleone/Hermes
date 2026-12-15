package database

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestOmnibusArtworkCacheRestart(t *testing.T) {
	ctx := context.Background()

	path := filepath.Join(
		t.TempDir(), "artwork-cache.db",
	)

	db, err := Open(path)

	if err != nil {
		t.Fatal(err)
	}

	defer func() { db.Close() }()

	const bookID = "artwork-cache-fixture"

	_, err = db.Exec(`
        INSERT INTO books(
            id,title,path,relative_path,format,
            size,modified,page_count,library_id
        ) VALUES(
            ?,?,?,?,'cbz',100,1,42,'default'
        )
    `, bookID, "Artwork fixture",
		"fixture.cbz", "fixture.cbz")

	if err != nil {
		t.Fatal(err)
	}

	fingerprint := strings.Repeat("a", 64)

	data := []byte(`[
        {
            "metronId": 123,
            "seriesId": 10,
            "number": "1",
            "coverHash": "0000000000000000",
            "source": "metron"
        }
    ]`)

	if err := SaveOmnibusArtworkCache(
		ctx, db, bookID, fingerprint, data,
	); err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)

	if err != nil {
		t.Fatal(err)
	}

	restored, err := LoadOmnibusArtworkCache(
		ctx, db, bookID, fingerprint,
	)

	if err != nil || !bytes.Equal(restored, data) {
		t.Fatal("Cached references not restored", err)
	}

	t.Log("Artwork reference cache survived database restart.")

	_, err = LoadOmnibusArtworkCache(
		ctx, db, bookID, strings.Repeat("b", 64),
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("Stale cache incorrectly returned", err)
	}

	t.Log("Changed collection fingerprint invalidates cache.")

	if err := SaveOmnibusArtworkCache(
		ctx, db, bookID, fingerprint,
		[]byte("invalid json"),
	); err == nil {
		t.Fatal("Invalid cache payload accepted")
	}

	if err := SaveOmnibusArtworkCache(
		ctx, db, bookID, "invalid",
		data,
	); err == nil {
		t.Fatal("Invalid fingerprint accepted")
	}

	t.Log("Invalid cache entries rejected.")
	t.Log("ARTWORK CACHE RESTART VALIDATION PASSED")
}
