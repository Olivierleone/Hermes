package database

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

func TestOmnibusQueueScaleAndIsolation(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "queue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2001; i++ {
		id := fmt.Sprintf("fixture-%04d", i)
		if _, err = tx.Exec(`INSERT INTO books(id,title,path,relative_path,format,size,modified,page_count,library_id) VALUES(?,?,?,?,'cbz',100,1,2,'default')`, id, id, id+".cbz", id+".cbz"); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2000; i++ {
		id := fmt.Sprintf("fixture-%04d", i)
		if err = ScheduleOmnibusAnalysis(ctx, db, id, "source-v1", "detector-v1"); err != nil {
			t.Fatal(i, err)
		}
		if i == 99 || i == 499 || i == 999 || i == 1999 {
			var count int
			if err = db.QueryRow(`SELECT count(*) FROM omnibus_analysis_jobs`).Scan(&count); err != nil || count != i+1 {
				t.Fatal("queue count", i, err)
			}
		}
	}
	if err = ScheduleOmnibusAnalysis(ctx, db, "fixture-2000", "source-v1", "detector-v1"); err != ErrAnalysisLimit {
		t.Fatal("queue cap not enforced", err)
	}
	if err = ScheduleOmnibusAnalysis(ctx, db, "fixture-0000", "source-v1", "detector-v1"); err != nil {
		t.Fatal("unchanged job not deduplicated", err)
	}
	job, err := ClaimOmnibusAnalysis(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err = PublishOmnibusAnalysis(ctx, db, job, "complete", []byte(`{"complete":true}`), []byte(`{"candidates":[]}`)); err != nil {
		t.Fatal(err)
	}
	if err = ScheduleOmnibusAnalysis(ctx, db, job.BookID, job.Fingerprint, job.Version); err != nil {
		t.Fatal(err)
	}
	got, err := GetOmnibusAnalysis(ctx, db, job.BookID)
	if err != nil || got.Status != "complete" {
		t.Fatal("unchanged archive rescheduled", err)
	}
	if err = ScheduleOmnibusAnalysis(ctx, db, job.BookID, "source-v2", job.Version); err != nil {
		t.Fatal(err)
	}
	if err = PublishOmnibusAnalysis(ctx, db, job, "complete", []byte(`{}`), []byte(`{"stale":true}`)); err != nil {
		t.Fatal(err)
	}
	got, err = GetOmnibusAnalysis(ctx, db, job.BookID)
	if err != nil || got.Status != "pending" || got.Fingerprint != "source-v2" {
		t.Fatal("stale worker published", err)
	}
	// Expired workers cannot publish after a replacement worker acquires a lease.
	if _, err = db.Exec(`UPDATE omnibus_analysis_jobs SET retry_at=0,updated_at=0 WHERE book_id=?`, job.BookID); err != nil {
		t.Fatal(err)
	}
	old, err := ClaimOmnibusAnalysis(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE omnibus_analysis_jobs SET updated_at=0 WHERE book_id=?`, old.BookID); err != nil {
		t.Fatal(err)
	}
	replacement, err := ClaimOmnibusAnalysis(ctx, db)
	if err != nil || replacement.BookID != old.BookID || replacement.Lease == old.Lease {
		t.Fatal("lease recovery", err)
	}
	if err = PublishOmnibusAnalysis(ctx, db, old, "complete", []byte(`{}`), []byte(`{"stale":true}`)); err != nil {
		t.Fatal(err)
	}
	got, err = GetOmnibusAnalysis(ctx, db, old.BookID)
	if err != nil || got.Status != "running" {
		t.Fatal("expired lease published", err)
	}
}
