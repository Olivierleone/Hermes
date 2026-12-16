package characterindex

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

func TestPersistentDiscovery(t *testing.T) {
	ctx := context.Background()

	filename := filepath.Join(
		t.TempDir(), "discovery.sqlite",
	)

	db, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	service, err := New(ctx, db, nil)

	if err != nil {
		t.Fatal(err)
	}

	store, err := NewDiscoveryStore(ctx, db)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
        INSERT INTO books (
            id,title,path,relative_path,
            format,size,modified,page_count
        )
        VALUES (
            'a','Comic A','a.cbz','a.cbz',
            'cbz',100,200,45
        )
    `)

	if err != nil {
		t.Fatal(err)
	}

	year, volume := 2000, 1

	source := DiscoverySource{
		BookID:   "a",
		Modified: 200,
		Size:     100,
		References: []omnibus.IssueReference{
			{
				Series:    "Ultimate Spider-Man",
				Number:    "1",
				StartYear: &year,
				RunVolume: &volume,
			},
		},
	}

	changed, err := store.Sync(ctx, source)

	if err != nil || !changed {
		t.Fatalf("initial discovery: %v %v", changed, err)
	}

	job, err := store.Load(ctx, "a")

	if err != nil || job.Status != "pending" {
		t.Fatal("missing pending discovery job")
	}

	if err := store.SaveResolved(
		ctx, job, []int{73959, 73959},
	); err == nil {
		t.Fatal("duplicate identities accepted")
	}

	if err := store.SaveResolved(
		ctx, job, []int{73959},
	); err != nil {
		t.Fatal(err)
	}

	job, err = store.Load(ctx, "a")

	if err != nil ||
		job.Status != "resolved" ||
		len(job.IssueIDs) != 1 {
		t.Fatal("resolved identities not persisted")
	}

	if err := store.Complete(ctx, job); err == nil {
		t.Fatal("unfinished ingestion marked complete")
	}

	now := time.Now()

	if err := store.Fail(ctx, job, now); err != nil {
		t.Fatal(err)
	}

	job, err = store.Load(ctx, "a")

	if err != nil ||
		job.Due(now) ||
		len(job.IssueIDs) != 1 {
		t.Fatal("retry scheduling lost resolved identities")
	}

	provider := &fixtureProvider{}

	if _, err := service.ImportIssue(
		ctx, provider, "a", 73959, 200, 100,
	); err != nil {
		t.Fatal(err)
	}

	if err := store.Complete(ctx, job); err != nil {
		t.Fatal(err)
	}

	job, err = store.Load(ctx, "a")

	if err != nil ||
		job.Status != "completed" ||
		job.Due(now) {
		t.Fatal("discovery completion failed")
	}

	oldJob := job

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer reopened.Close()

	store, err = NewDiscoveryStore(ctx, reopened)

	if err != nil {
		t.Fatal(err)
	}

	changed, err = store.Sync(ctx, source)

	if err != nil || changed {
		t.Fatal("unchanged metadata requeued")
	}

	job, err = store.Load(ctx, "a")

	if err != nil || job.Status != "completed" {
		t.Fatal("restart lost completed discovery")
	}

	// Correct the issue metadata without changing
	// the physical archive revision.
	source.References[0].Number = "2"

	changed, err = store.Sync(ctx, source)

	if err != nil || !changed {
		t.Fatal("metadata correction not detected")
	}

	job, err = store.Load(ctx, "a")

	if err != nil ||
		job.Status != "pending" ||
		job.Fingerprint == oldJob.Fingerprint {
		t.Fatal("metadata correction did not reset job")
	}

	characters, err := database.ListBookCharacters(
		ctx, reopened, "a",
	)

	if err != nil || len(characters) != 0 {
		t.Fatal("obsolete character appearances retained")
	}

	var identities int

	err = reopened.QueryRow(`
        SELECT COUNT(*) FROM characters
    `).Scan(&identities)

	if err != nil || identities != 2 {
		t.Fatal("shared character identities deleted")
	}

	if err := store.SaveResolved(
		ctx, oldJob, []int{73959},
	); err == nil {
		t.Fatal("stale identity response accepted")
	}

	if err := store.SaveResolved(
		ctx, job, []int{73960},
	); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < MaxDiscoveryAttempts; i++ {
		job, err = store.Load(ctx, "a")

		if err != nil {
			t.Fatal(err)
		}

		if err := store.Fail(ctx, job, now); err != nil {
			t.Fatal(err)
		}

		now = now.Add(time.Hour)
	}

	job, err = store.Load(ctx, "a")

	if err != nil ||
		job.Attempts != MaxDiscoveryAttempts ||
		job.Due(now) {
		t.Fatal("exhausted retry remained eligible")
	}

	source.Modified = 199

	if _, err := store.Sync(ctx, source); err == nil {
		t.Fatal("stale archive discovery accepted")
	}

	t.Log("Persistent discovery and identity validation passed.")
	t.Log("Retry scheduling and exhaustion passed.")
	t.Log("Restart completion persistence passed.")
	t.Log("Metadata-only changes invalidate obsolete associations.")
	t.Log("Shared characters and artwork remain intact.")
	t.Log("Stale responses and archive revisions rejected.")
}
