package characterindex

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

func TestIdentityBridgePersistence(t *testing.T) {
	ctx := context.Background()
	filename := filepath.Join(t.TempDir(), "identity.sqlite")

	db, err := database.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()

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
            'bridge','Collection','bridge.cbz',
            'bridge.cbz','cbz',100,200,45
        )
    `)
	if err != nil {
		t.Fatal(err)
	}

	year, volume := 2000, 1

	source := DiscoverySource{
		BookID:   "bridge",
		Modified: 200,
		Size:     100,
		References: []omnibus.IssueReference{
			{
				GCDID:     "101",
				Series:    "Ultimate Spider-Man",
				Number:    "1",
				StartYear: &year,
				RunVolume: &volume,
			},
			{
				GCDID:     "102",
				Series:    "Ultimate Spider-Man",
				Number:    "2",
				StartYear: &year,
				RunVolume: &volume,
			},
			{
				GCDID:          "103",
				CollectionRole: "cover_only",
			},
		},
	}

	changed, err := store.Sync(ctx, source)
	if err != nil || !changed {
		t.Fatalf("initial sync: %v %v", changed, err)
	}

	job, err := store.Load(ctx, source.BookID)
	if err != nil {
		t.Fatal(err)
	}

	resolved := []omnibus.MetronSeriesReference{
		bridgeReference("102", 502),
		bridgeReference("101", 501),
	}

	want := []IssueIdentity{
		{GCDID: "101", MetronID: 501},
		{GCDID: "102", MetronID: 502},
	}

	t.Run("invalid bridge rejected", func(t *testing.T) {
		invalid := []omnibus.MetronSeriesReference{
			bridgeReference("101", 501),
			bridgeReference("102", 501),
		}

		if err := store.SaveResolvedIdentities(
			ctx, job, source, invalid,
		); err == nil {
			t.Fatal("conflicting bridge accepted")
		}

		current, err := store.Load(ctx, source.BookID)
		if err != nil || current.Status != "pending" ||
			len(current.IssueIDs) != 0 {
			t.Fatal("invalid bridge modified discovery")
		}
	})

	t.Run("transaction rollback", func(t *testing.T) {
		_, err := db.Exec(`
            CREATE TRIGGER fixture_reject_identity
            BEFORE INSERT ON character_discovery_identities
            WHEN NEW.gcd_id='102'
            BEGIN
                SELECT RAISE(ABORT,'fixture failure');
            END
        `)
		if err != nil {
			t.Fatal(err)
		}

		defer func() {
			if _, err := db.Exec(`
                DROP TRIGGER fixture_reject_identity
            `); err != nil {
				t.Error(err)
			}
		}()

		if err := store.SaveResolvedIdentities(
			ctx, job, source, resolved,
		); err == nil {
			t.Fatal("expected transaction failure")
		}

		current, err := store.Load(ctx, source.BookID)
		if err != nil || current.Status != "pending" ||
			len(current.IssueIDs) != 0 {
			t.Fatal("discovery update was not rolled back")
		}

		var count int
		err = db.QueryRow(`
            SELECT COUNT(*)
            FROM character_discovery_identities
            WHERE book_id='bridge'
        `).Scan(&count)

		if err != nil || count != 0 {
			t.Fatal("partial identity transaction persisted")
		}
	})

	t.Run("atomic persistence", func(t *testing.T) {
		if err := store.SaveResolvedIdentities(
			ctx, job, source, resolved,
		); err != nil {
			t.Fatal(err)
		}

		current, err := store.Load(ctx, source.BookID)
		if err != nil || current.Status != "resolved" {
			t.Fatal("discovery not resolved")
		}

		if !reflect.DeepEqual(
			current.IssueIDs, []int{501, 502},
		) {
			t.Fatalf("unexpected issue IDs: %v", current.IssueIDs)
		}

		identities, err := store.LoadIssueIdentities(ctx, current)
		if err != nil || !reflect.DeepEqual(identities, want) {
			t.Fatalf("unexpected bridge: %v %v", identities, err)
		}
	})

	t.Run("restart persistence", func(t *testing.T) {
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}

		reopened, err := database.Open(filename)
		if err != nil {
			t.Fatal(err)
		}
		db = reopened

		store, err = NewDiscoveryStore(ctx, db)
		if err != nil {
			t.Fatal(err)
		}

		current, err := store.Load(ctx, source.BookID)
		if err != nil {
			t.Fatal(err)
		}

		identities, err := store.LoadIssueIdentities(ctx, current)
		if err != nil || !reflect.DeepEqual(identities, want) {
			t.Fatalf("restart lost bridge: %v %v", identities, err)
		}

		changed, err := store.Sync(ctx, source)
		if err != nil || changed {
			t.Fatal("unchanged source unnecessarily reset")
		}
	})

	t.Run("physical revision guard", func(t *testing.T) {
		_, err := db.Exec(`
            UPDATE books SET modified=201 WHERE id='bridge'
        `)
		if err != nil {
			t.Fatal(err)
		}

		identities, err := store.LoadIssueIdentities(ctx, job)
		if err != nil || len(identities) != 0 {
			t.Fatal("obsolete archive identities exposed")
		}

		_, err = db.Exec(`
            UPDATE books SET modified=200 WHERE id='bridge'
        `)
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("metadata invalidation", func(t *testing.T) {
		oldSource := source
		oldSource.References = append(
			[]omnibus.IssueReference(nil),
			source.References...,
		)

		source.References[0].GCDID = "201"
		source.References[0].Number = "3"

		changed, err := store.Sync(ctx, source)
		if err != nil || !changed {
			t.Fatal("metadata change not detected")
		}

		identities, err := store.LoadIssueIdentities(ctx, job)
		if err != nil || len(identities) != 0 {
			t.Fatal("obsolete mappings exposed")
		}

		var count int
		err = db.QueryRow(`
            SELECT COUNT(*)
            FROM character_discovery_identities
            WHERE book_id='bridge'
        `).Scan(&count)

		if err != nil || count != 0 {
			t.Fatal("obsolete mappings retained")
		}

		if err := store.SaveResolvedIdentities(
			ctx, job, oldSource, resolved,
		); err == nil {
			t.Fatal("stale discovery response accepted")
		}
	})

	t.Run("legacy compatibility", func(t *testing.T) {
		current, err := store.Load(ctx, source.BookID)
		if err != nil {
			t.Fatal(err)
		}

		if err := store.SaveResolved(
			ctx, current, []int{601, 502},
		); err != nil {
			t.Fatal(err)
		}

		current, err = store.Load(ctx, source.BookID)
		if err != nil || current.Status != "resolved" {
			t.Fatal("legacy resolution failed")
		}

		identities, err := store.LoadIssueIdentities(ctx, current)
		if err != nil || len(identities) != 0 {
			t.Fatal("legacy IDs incorrectly treated as GCD evidence")
		}
	})
}
