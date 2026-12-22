package characterindex

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

func TestLegacyIdentityBackfill(t *testing.T) {
	ctx := context.Background()

	db, err := database.Open(
		filepath.Join(t.TempDir(), "backfill.sqlite"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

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
            'legacy','Collection','legacy.cbz',
            'legacy.cbz','cbz',100,200,45
        )
    `)
	if err != nil {
		t.Fatal(err)
	}

	source := DiscoverySource{
		BookID:   "legacy",
		Modified: 200,
		Size:     100,
		References: []omnibus.IssueReference{
			{GCDID: "101"},
			{GCDID: "102"},
			{GCDID: "103", CollectionRole: "cover_only"},
		},
	}

	if _, err := store.Sync(ctx, source); err != nil {
		t.Fatal(err)
	}

	load := func() DiscoveryJob {
		t.Helper()
		job, err := store.Load(ctx, source.BookID)
		if err != nil {
			t.Fatal(err)
		}
		return job
	}

	if err := store.SaveResolved(
		ctx, load(), []int{501, 999},
	); err != nil {
		t.Fatal(err)
	}

	for _, id := range []int{501, 999} {
		_, err := db.Exec(`
            INSERT INTO character_index_completed (
                book_id,issue_id,source_modified,
                source_size,index_version
            )
            VALUES ('legacy',?,200,100,?)
        `, id, IndexVersion)

		if err != nil {
			t.Fatal(err)
		}
	}

	if err := store.Complete(ctx, load()); err != nil {
		t.Fatal(err)
	}

	countImport := func(id int) int {
		t.Helper()

		var count int
		err := db.QueryRow(`
            SELECT COUNT(*)
            FROM character_index_completed
            WHERE book_id='legacy' AND issue_id=?
        `, id).Scan(&count)

		if err != nil {
			t.Fatal(err)
		}
		return count
	}

	legacy := load()

	if legacy.Status != "completed" {
		t.Fatal("legacy fixture not completed")
	}

	t.Run("missing catalog evidence skipped", func(t *testing.T) {
		unsupported := source
		unsupported.References = []omnibus.IssueReference{
			{Series: "Unknown", Number: "1"},
		}

		reopened, err := store.ReopenLegacyIdentityJob(
			ctx, legacy, unsupported,
		)

		if err != nil || reopened {
			t.Fatalf("unsupported source reopened: %v", err)
		}
	})

	t.Run("legacy job reopened once", func(t *testing.T) {
		reopened, err := store.ReopenLegacyIdentityJob(
			ctx, legacy, source,
		)
		if err != nil || !reopened {
			t.Fatalf("backfill not scheduled: %v", err)
		}

		current := load()

		if current.Status != "pending" ||
			len(current.IssueIDs) != 0 ||
			current.Attempts != 0 {
			t.Fatal("invalid reopened state")
		}

		if countImport(501) != 1 ||
			countImport(999) != 1 {
			t.Fatal("existing imports prematurely removed")
		}

		reopened, err = store.ReopenLegacyIdentityJob(
			ctx, current, source,
		)

		if err != nil || reopened {
			t.Fatal("pending job reopened again")
		}
	})

	t.Run("retry budget preserved", func(t *testing.T) {
		now := time.Now()

		if err := store.Fail(ctx, load(), now); err != nil {
			t.Fatal(err)
		}

		current := load()

		reopened, err := store.ReopenLegacyIdentityJob(
			ctx, current, source,
		)

		if err != nil || reopened {
			t.Fatal("retrying job reopened")
		}

		if current.Attempts != 1 || current.Due(now) {
			t.Fatal("retry backoff not preserved")
		}

		if load().Attempts != 1 {
			t.Fatal("retry counter reset")
		}
	})

	t.Run("verified imports preserved", func(t *testing.T) {
		resolved := []omnibus.MetronSeriesReference{
			bridgeReference("101", 501),
			bridgeReference("102", 502),
		}

		if err := store.SaveResolvedIdentities(
			ctx, load(), source, resolved,
		); err != nil {
			t.Fatal(err)
		}

		if countImport(501) != 1 {
			t.Fatal("verified existing import deleted")
		}

		if countImport(999) != 0 {
			t.Fatal("obsolete import retained")
		}

		if countImport(502) != 0 {
			t.Fatal("unindexed issue marked completed")
		}

		if err := store.Complete(ctx, load()); err == nil {
			t.Fatal("incomplete backfill marked completed")
		}

		identities, err := store.LoadIssueIdentities(
			ctx, load(),
		)

		if err != nil || len(identities) != 2 {
			t.Fatalf("verified mappings missing: %v", err)
		}
	})

	t.Run("verified job not reopened", func(t *testing.T) {
		reopened, err := store.ReopenLegacyIdentityJob(
			ctx, load(), source,
		)

		if err != nil || reopened {
			t.Fatal("verified job unnecessarily reopened")
		}
	})

	t.Run("retry exhaustion not reset", func(t *testing.T) {
		source.References[0].GCDID = "201"

		if _, err := store.Sync(ctx, source); err != nil {
			t.Fatal(err)
		}

		now := time.Now()

		for i := 0; i < MaxDiscoveryAttempts; i++ {
			if err := store.Fail(ctx, load(), now); err != nil {
				t.Fatal(err)
			}
		}

		reopened, err := store.ReopenLegacyIdentityJob(
			ctx, load(), source,
		)

		if err != nil || reopened {
			t.Fatal("exhausted job reopened")
		}

		current := load()

		if current.Attempts != MaxDiscoveryAttempts ||
			current.Due(now.Add(24*time.Hour)) {
			t.Fatal("retry exhaustion bypassed")
		}
	})
}
