package api

import (
	"context"
	"path/filepath"
	"testing"

	"hermes/internal/characterindex"
	"hermes/internal/database"
)

func TestCharacterDiscoveryVisibility(t *testing.T) {
	ctx := context.Background()

	db, err := database.Open(
		filepath.Join(t.TempDir(), "visibility.sqlite"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	_, err = db.Exec(`
        INSERT INTO books (
            id,title,path,relative_path,
            format,size,modified,page_count
        ) VALUES (
            'a','Comic A','a.cbz','a.cbz',
            'cbz',100,200,45
        )
    `)

	if err != nil {
		t.Fatal(err)
	}

	check := func(
		fingerprint string,
		modified int64,
		expected bool,
	) {
		t.Helper()

		visible, err := characterDiscoveryVisible(
			ctx, db, "a", modified, 100, fingerprint,
		)

		if err != nil || visible != expected {
			t.Fatalf(
				"visibility=%v expected=%v err=%v",
				visible, expected, err,
			)
		}
	}

	check("original", 200, false)

	_, err = db.Exec(`
        INSERT INTO character_discovery_jobs (
            book_id,source_modified,source_size,
            fingerprint,resolver_version,status
        ) VALUES (
            'a',200,100,'original',?,'pending'
        )
    `, characterindex.DiscoveryVersion)

	if err != nil {
		t.Fatal(err)
	}

	check("original", 200, false)

	for _, status := range []string{
		"resolved", "failed", "completed",
	} {
		_, err = db.Exec(`
            UPDATE character_discovery_jobs
            SET status=?
            WHERE book_id='a'
        `, status)

		if err != nil {
			t.Fatal(err)
		}

		check(
			"original", 200, status == "completed",
		)
	}

	check("corrected-metadata", 200, false)
	check("original", 201, false)

	_, err = db.Exec(`
        UPDATE books
        SET modified=201
        WHERE id='a'
    `)

	if err != nil {
		t.Fatal(err)
	}

	check("original", 200, false)

	t.Log("Pending and incomplete discoveries remain hidden.")
	t.Log("Completed current discoveries are visible.")
	t.Log("Changed metadata fingerprints rejected.")
	t.Log("Changed archive revisions rejected.")
}
