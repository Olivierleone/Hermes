package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestDiscoverOmnibusBooksBounded(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "discovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()

	fixtures := []struct {
		id        string
		title     string
		format    string
		available int
	}{
		{"a", "Spider-Man Omnibus", "cbz", 1},
		{"b", "Spider-Man Issue 1", "cbz", 1},
		{"c", "Thor OMNIBUS", "cbr", 1},
		{"d", "Unavailable Omnibus", "cbz", 0},
		{"e", "Unsupported Omnibus", "pdf", 1},
		{"f", "Avengers Omnibus", "cbz", 1},
	}

	for _, row := range fixtures {
		_, err := db.Exec(`
INSERT INTO books(
    id,title,path,relative_path,format,
    size,modified,page_count,available,library_id
)
VALUES(?,?,?,?,?,100,1,900,?,'default')
`, row.id, row.title, row.id+"."+row.format,
			row.id+"."+row.format,
			row.format, row.available)

		if err != nil {
			t.Fatal(err)
		}
	}

	ids, err := DiscoverOmnibusBooks(ctx, db, "", 2)

	if err != nil {
		t.Fatal(err)
	}

	if len(ids) != 2 || ids[0] != "a" || ids[1] != "c" {
		t.Fatalf("unexpected first batch: %v", ids)
	}

	ids, err = DiscoverOmnibusBooks(ctx, db, "c", 2)

	if err != nil {
		t.Fatal(err)
	}

	if len(ids) != 1 || ids[0] != "f" {
		t.Fatalf("unexpected second batch: %v", ids)
	}

	ids, err = DiscoverOmnibusBooks(ctx, db, "f", 2)

	if err != nil || len(ids) != 0 {
		t.Fatalf("expected exhausted cursor: %v %v", ids, err)
	}

	if _, err := DiscoverOmnibusBooks(ctx, db, "", 65); err != ErrAnalysisLimit {
		t.Fatalf("discovery limit not enforced: %v", err)
	}

	if err := ScheduleOmnibusAnalysis(
		ctx, db, "a", "archive-v1", "detector-v1",
	); err != nil {
		t.Fatal(err)
	}

	count, err := CountQueuedOmnibusJobs(ctx, db)

	if err != nil || count != 1 {
		t.Fatalf("expected one queued job: %d %v", count, err)
	}

	job, err := ClaimOmnibusAnalysis(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	if err := PublishOmnibusAnalysis(
		ctx, db, job, "complete",
		[]byte(`{}`), []byte(`{}`),
	); err != nil {
		t.Fatal(err)
	}

	count, err = CountQueuedOmnibusJobs(ctx, db)

	if err != nil || count != 0 {
		t.Fatalf("completed job counted in backlog: %d %v", count, err)
	}
}
