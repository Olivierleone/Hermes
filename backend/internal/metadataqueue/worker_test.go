package metadataqueue

import (
	"archive/zip"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/activity"
	"hermes/internal/database"
	"hermes/internal/metadata"
)

// createWorkerFixture creates an authorized library,
// a temporary CBZ archive and its database record.
func createWorkerFixture(
	t *testing.T,
) (*sql.DB, string) {
	t.Helper()

	root := t.TempDir()
	t.Setenv("HERMES_ALLOWED_ROOTS", root)

	directory := filepath.Join(root, "Batman (2016)")

	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(
		directory, "Batman 012 (2017).cbz",
	)

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	entry, err := writer.Create("ComicInfo.xml")
	if err != nil {
		file.Close()
		t.Fatal(err)
	}

	_, err = entry.Write([]byte(`
<ComicInfo>
    <Title>Test Issue</Title>
    <Series>Batman</Series>
    <Number>12</Number>
    <Year>2017</Year>
    <Publisher>DC</Publisher>
</ComicInfo>`))

	if err != nil {
		file.Close()
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		file.Close()
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	db, err := database.Open(
		filepath.Join(t.TempDir(), "hermes.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`
UPDATE libraries
SET root_path = ?
WHERE id = 'default'
`, root)

	if err != nil {
		t.Fatal(err)
	}

	const bookID = "metadata-worker-test"

	_, err = db.Exec(`
INSERT INTO books (
    id, title, path, relative_path,
    format, size, modified, library_id
)
VALUES (?, ?, ?, ?, 'cbz', ?, ?, 'default')
`,
		bookID,
		"Batman 012",
		filename,
		"Batman (2016)/Batman 012 (2017).cbz",
		info.Size(),
		info.ModTime().UnixNano(),
	)

	if err != nil {
		t.Fatal(err)
	}

	return db, bookID
}

// startTestWorker starts an isolated worker and registers
// cancellation and shutdown verification.
func startTestWorker(
	t *testing.T,
	db *sql.DB,
) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		defer close(done)
		New(db).Run(ctx)
	}()

	t.Cleanup(func() {
		cancel()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("metadata worker did not stop")
		}
	})
}

// waitForMetadata waits for successful metadata publication
// within a bounded integration test deadline.
func waitForMetadata(
	t *testing.T,
	db *sql.DB,
	bookID string,
) database.BookMetadata {
	t.Helper()

	deadline := time.Now().Add(8 * time.Second)

	for time.Now().Before(deadline) {
		result, err := database.GetBookMetadata(db, bookID)

		if err == nil {
			return result
		}

		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatal(err)
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Fatal("metadata extraction timed out")
	return database.BookMetadata{}
}

// TestWorkerAutomaticExtraction verifies automatic
// scheduling, extraction and series publication.
func TestWorkerAutomaticExtraction(t *testing.T) {
	db, bookID := createWorkerFixture(t)

	startTestWorker(t, db)

	result := waitForMetadata(t, db, bookID)

	if result.Title != "Test Issue" ||
		result.Series != "Batman" ||
		result.Number != "12" ||
		result.Publisher != "DC" {
		t.Fatalf("incorrect metadata: %+v", result)
	}

	series, err := database.GetBookSeries(db, bookID)
	if err != nil {
		t.Fatal(err)
	}

	if series.StartYear == nil ||
		*series.StartYear != 2016 {
		t.Fatal("incorrect series starting year")
	}

	var status string

	err = db.QueryRow(`
SELECT status FROM metadata_jobs
WHERE book_id = ? AND parser_version = ?
`, bookID, metadata.ParserVersion).Scan(&status)

	if err != nil || status != "completed" {
		t.Fatalf("incorrect job status: %s, %v", status, err)
	}
}

// TestWorkerReaderPriority verifies extraction is
// deferred while interactive reading is active.
func TestWorkerReaderPriority(t *testing.T) {
	db, bookID := createWorkerFixture(t)

	release := activity.Reader.Begin()
	defer release()

	startTestWorker(t, db)

	time.Sleep(2200 * time.Millisecond)

	_, err := database.GetBookMetadata(db, bookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("reader priority failed: %v", err)
	}

	release()

	waitForMetadata(t, db, bookID)
}

// TestWorkerCoverCoordination verifies metadata
// extraction waits for active cover generation.
func TestWorkerCoverCoordination(t *testing.T) {
	db, bookID := createWorkerFixture(t)

	if !activity.Background.TryBeginCover() {
		t.Fatal("cover reservation rejected")
	}

	held := true

	defer func() {
		if held {
			activity.Background.EndCover()
		}
	}()

	startTestWorker(t, db)

	time.Sleep(2200 * time.Millisecond)

	_, err := database.GetBookMetadata(db, bookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("cover coordination failed: %v", err)
	}

	activity.Background.EndCover()
	held = false

	waitForMetadata(t, db, bookID)
}

// TestWorkerCancellation verifies a cancelled worker
// does not claim or process new extraction jobs.
func TestWorkerCancellation(t *testing.T) {
	db, bookID := createWorkerFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	New(db).Run(ctx)

	_, err := database.GetBookMetadata(db, bookID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("cancelled worker processed metadata: %v", err)
	}
}

// TestWorkerUnauthorizedArchive verifies archives
// outside permitted roots cannot publish metadata.
func TestWorkerUnauthorizedArchive(t *testing.T) {
	db, bookID := createWorkerFixture(t)

	t.Setenv("HERMES_ALLOWED_ROOTS", t.TempDir())

	startTestWorker(t, db)

	deadline := time.Now().Add(8 * time.Second)

	for time.Now().Before(deadline) {
		var status string

		err := db.QueryRow(`
SELECT status FROM metadata_jobs
WHERE book_id = ?
`, bookID).Scan(&status)

		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Fatal(err)
		}

		if status == "failed" {
			_, err := database.GetBookMetadata(db, bookID)

			if !errors.Is(err, sql.ErrNoRows) {
				t.Fatal("unauthorized metadata was published")
			}

			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Fatal("unauthorized extraction was not rejected")
}
