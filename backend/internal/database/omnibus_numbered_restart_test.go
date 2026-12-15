package database

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"hermes/internal/omnibus"
)

func TestNumberedRecognitionDatabaseRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recognition.db")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()

	const bookID = "numbered-restart-fixture"
	const fingerprint = "recognition-source-v1"
	const version = "recognition-detector-v1"

	_, err = db.Exec(`
        INSERT INTO books(
            id,title,path,relative_path,format,
            size,modified,page_count,library_id
        ) VALUES(
            ?,?,?,?,'cbz',100,1,899,'default'
        )`,
		bookID,
		"Recognition fixture",
		"fixture.cbz",
		"fixture.cbz",
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := ScheduleOmnibusAnalysis(
		ctx, db, bookID, fingerprint, version,
	); err != nil {
		t.Fatal(err)
	}

	job, err := ClaimOmnibusAnalysis(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	state := omnibus.NewNumberedRecognitionState()
	state.Status = "recovering"
	state.Next = 2

	state.Observations = []omnibus.NumberedObservation{
		{
			Page:       585,
			Number:     "27",
			Confidence: .99,
			Status:     "review_required",
		},
		{
			Page:       623,
			Number:     "29",
			Confidence: .99,
			Status:     "review_required",
		},
	}

	state.Gaps = []omnibus.NumberedGap{
		{
			Issue:         28,
			FirstPage:     586,
			LastPage:      622,
			PredictedPage: 604,
		},
	}

	state.NextSearch = 1

	type checkpoint struct {
		Numbered *omnibus.NumberedRecognitionState `json:"numbered"`
	}

	encoded, err := json.Marshal(checkpoint{
		Numbered: state,
	})

	if err != nil {
		t.Fatal(err)
	}

	if err := PublishOmnibusAnalysis(
		ctx, db, job, "pending",
		encoded, []byte(`{}`),
	); err != nil {
		t.Fatal(err)
	}

	t.Log("Recognition checkpoint committed to SQLite.")

	// Close and reopen the actual database file.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}

	stored, err := GetOmnibusAnalysis(ctx, db, bookID)
	if err != nil {
		t.Fatal(err)
	}

	var restored checkpoint

	if err := json.Unmarshal(
		stored.Checkpoint, &restored,
	); err != nil {
		t.Fatal(err)
	}

	if stored.Status != "pending" ||
		!reflect.DeepEqual(state, restored.Numbered) {
		t.Fatal("Recognition checkpoint lost after reopening")
	}

	if err := restored.Numbered.Validate(2); err != nil {
		t.Fatal(err)
	}

	pages := omnibus.NumberedGapSearchOrder(
		restored.Numbered.Gaps[restored.Numbered.NextGap],
		omnibus.NumberedRecoverySearchLimit,
	)

	nextPage := pages[restored.Numbered.NextSearch]

	if nextPage != 603 {
		t.Fatal("Incorrect restart page", nextPage)
	}

	t.Log("Database reopened successfully.")
	t.Log("Candidate cursor preserved:", restored.Numbered.Next)
	t.Log("Recovery cursor preserved:", restored.Numbered.NextSearch)
	t.Log("Next physical page:", nextPage)

	// Avoid waiting for the normal retry delay.
	if _, err := db.Exec(`
        UPDATE omnibus_analysis_jobs
        SET retry_at=0
        WHERE book_id=?`, bookID,
	); err != nil {
		t.Fatal(err)
	}

	abandoned, err := ClaimOmnibusAnalysis(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	// Simulate a worker that terminated before publishing.
	if _, err := db.Exec(`
        UPDATE omnibus_analysis_jobs
        SET updated_at=0
        WHERE book_id=?`, bookID,
	); err != nil {
		t.Fatal(err)
	}

	replacement, err := ClaimOmnibusAnalysis(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	if replacement.Lease == abandoned.Lease {
		t.Fatal("Expired worker lease was reused")
	}

	if string(replacement.Checkpoint) != string(encoded) {
		t.Fatal("Checkpoint lost during lease recovery")
	}

	if err := PublishOmnibusAnalysis(
		ctx, db, abandoned, "complete",
		[]byte(`{}`), []byte(`{"stale":true}`),
	); err != nil {
		t.Fatal(err)
	}

	stored, err = GetOmnibusAnalysis(ctx, db, bookID)

	if err != nil ||
		stored.Status != "running" ||
		string(stored.Checkpoint) != string(encoded) {
		t.Fatal("Expired worker modified recognition state", err)
	}

	t.Log("Expired worker cannot overwrite progress.")

	if err := PublishOmnibusAnalysis(
		ctx, db, replacement, "pending",
		encoded, []byte(`{}`),
	); err != nil {
		t.Fatal(err)
	}

	// Changing the source must invalidate recognition.
	if err := ScheduleOmnibusAnalysis(
		ctx, db, bookID, "recognition-source-v2", version,
	); err != nil {
		t.Fatal(err)
	}

	stored, err = GetOmnibusAnalysis(ctx, db, bookID)

	if err != nil ||
		string(stored.Checkpoint) != "{}" ||
		stored.Status != "pending" {
		t.Fatal("Stale recognition checkpoint retained", err)
	}

	t.Log("Source fingerprint invalidation passed.")
	t.Log("DATABASE RESTART VALIDATION PASSED")
}
