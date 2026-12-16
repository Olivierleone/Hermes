package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAtomicCharacterPublication(t *testing.T) {
	ctx := context.Background()

	db, err := Open(filepath.Join(
		t.TempDir(), "atomic.sqlite",
	))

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

	original := []CharacterImport{
		{
			ExternalID: 145,
			Name:       "Spider-Man",
		},
	}

	_, err = SaveIndexedMetronIssueCharacters(
		ctx, db, "a", 73959,
		200, 100, original, 1,
	)

	if err != nil {
		t.Fatal(err)
	}

	// Force the final completion write to fail.
	// The old appearances must remain intact.
	_, err = db.Exec(`
        CREATE TRIGGER reject_character_completion
        BEFORE UPDATE ON character_index_completed
        BEGIN
            SELECT RAISE(
                ABORT,'simulated completion failure'
            );
        END
    `)

	if err != nil {
		t.Fatal(err)
	}

	replacement := []CharacterImport{
		{
			ExternalID: 595,
			Name:       "Aunt May",
		},
	}

	_, err = SaveIndexedMetronIssueCharacters(
		ctx, db, "a", 73959,
		200, 100, replacement, 2,
	)

	if err == nil {
		t.Fatal("expected transaction failure")
	}

	profiles, err := ListBookCharacters(
		ctx, db, "a",
	)

	if err != nil ||
		len(profiles) != 1 ||
		profiles[0].Name != "Spider-Man" {
		t.Fatalf(
			"partial publication detected: %+v %v",
			profiles, err,
		)
	}

	var version int

	err = db.QueryRow(`
        SELECT index_version
        FROM character_index_completed
        WHERE book_id='a' AND issue_id=73959
    `).Scan(&version)

	if err != nil || version != 1 {
		t.Fatal("original completion was not preserved")
	}

	_, err = db.Exec(
		"DROP TRIGGER reject_character_completion",
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = SaveIndexedMetronIssueCharacters(
		ctx, db, "a", 73959,
		200, 100, replacement, 2,
	)

	if err != nil {
		t.Fatal(err)
	}

	profiles, err = ListBookCharacters(
		ctx, db, "a",
	)

	if err != nil ||
		len(profiles) != 1 ||
		profiles[0].Name != "Aunt May" {
		t.Fatal("successful publication not applied")
	}

	err = db.QueryRow(`
        SELECT index_version
        FROM character_index_completed
        WHERE book_id='a' AND issue_id=73959
    `).Scan(&version)

	if err != nil || version != 2 {
		t.Fatal("new completion missing")
	}

	// An explicitly empty issue must also complete.
	_, err = SaveIndexedMetronIssueCharacters(
		ctx, db, "a", 73959,
		200, 100, nil, 3,
	)

	if err != nil {
		t.Fatal(err)
	}

	profiles, err = ListBookCharacters(
		ctx, db, "a",
	)

	if err != nil || len(profiles) != 0 {
		t.Fatal("empty issue refresh failed")
	}

	err = db.QueryRow(`
        SELECT index_version
        FROM character_index_completed
        WHERE book_id='a' AND issue_id=73959
    `).Scan(&version)

	if err != nil || version != 3 {
		t.Fatal("empty issue completion missing")
	}

	t.Log("Failed completion rolled back appearances.")
	t.Log("Previous successful publication preserved.")
	t.Log("Successful imports committed atomically.")
	t.Log("Empty issue completion passed.")
}
