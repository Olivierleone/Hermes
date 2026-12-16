package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestCharacterPersistence(t *testing.T) {
	db, err := Open(filepath.Join(
		t.TempDir(), "characters.sqlite",
	))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()

	if _, err := db.Exec(`
        INSERT INTO books (
            id, title, path, relative_path,
            format, size, modified, page_count
        ) VALUES
            ('book-a', 'Comic A', 'a.cbz',
             'a.cbz', 'cbz', 100, 200, 45),
            ('book-b', 'Comic B', 'b.cbz',
             'b.cbz', 'cbz', 100, 200, 45)
    `); err != nil {
		t.Fatal(err)
	}

	spider := CharacterImport{
		ExternalID: 145,
		Name:       "Spider-Man",
		ImageURL:   "https://example.invalid/spider.jpg",
	}

	may := CharacterImport{
		ExternalID: 595,
		Name:       "Aunt May",
	}

	characters := []CharacterImport{spider, may}

	first, err := SaveMetronIssueCharacters(
		ctx, db, "book-a", 73959,
		200, 100, characters,
	)

	if err != nil {
		t.Fatal(err)
	}

	if first.Characters != 2 ||
		first.References != 1 {
		t.Fatalf("unexpected import: %+v", first)
	}

	again, err := SaveMetronIssueCharacters(
		ctx, db, "book-a", 73959,
		200, 100, characters,
	)

	if err != nil || again.References != 0 {
		t.Fatalf("duplicate import: %+v %v", again, err)
	}

	// A second issue inside the same omnibus.
	if _, err := SaveMetronIssueCharacters(
		ctx, db, "book-a", 73960,
		200, 100, []CharacterImport{spider},
	); err != nil {
		t.Fatal(err)
	}

	// A separate archive containing the same character.
	if _, err := SaveMetronIssueCharacters(
		ctx, db, "book-b", 73959,
		200, 100, []CharacterImport{spider},
	); err != nil {
		t.Fatal(err)
	}

	var identities int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM characters",
	).Scan(&identities); err != nil {
		t.Fatal(err)
	}

	if identities != 2 {
		t.Fatalf("expected two identities, got %d", identities)
	}

	refs, err := ListBookCharacters(ctx, db, "book-a")

	if err != nil || len(refs) != 3 {
		t.Fatalf("unexpected appearances: %+v %v", refs, err)
	}

	// Refresh only the first issue.
	if _, err := SaveMetronIssueCharacters(
		ctx, db, "book-a", 73959,
		200, 100, []CharacterImport{spider},
	); err != nil {
		t.Fatal(err)
	}

	refs, err = ListBookCharacters(ctx, db, "book-a")

	if err != nil || len(refs) != 2 {
		t.Fatalf("issue refresh failed: %+v %v", refs, err)
	}

	// An invalid refresh must preserve existing associations.
	if _, err := SaveMetronIssueCharacters(
		ctx, db, "book-a", 73959,
		200, 100, []CharacterImport{spider, spider},
	); err == nil {
		t.Fatal("duplicate input accepted")
	}

	refs, err = ListBookCharacters(ctx, db, "book-a")

	if err != nil || len(refs) != 2 {
		t.Fatal("invalid refresh damaged existing associations")
	}

	if _, err := db.Exec(`
        UPDATE books
        SET modified = 201
        WHERE id = 'book-a'
    `); err != nil {
		t.Fatal(err)
	}

	refs, err = ListBookCharacters(ctx, db, "book-a")

	if err != nil || len(refs) != 0 {
		t.Fatal("stale archive associations exposed")
	}

	if _, err := SaveMetronIssueCharacters(
		ctx, db, "book-a", 73959,
		200, 100, characters,
	); err == nil {
		t.Fatal("stale archive import accepted")
	}

	refs, err = ListBookCharacters(ctx, db, "book-b")

	if err != nil || len(refs) != 1 {
		t.Fatal("unrelated archive damaged")
	}

	var variants int

	if err := db.QueryRow(
		"SELECT COUNT(*) FROM character_variants",
	).Scan(&variants); err != nil {
		t.Fatal(err)
	}

	if variants != 0 {
		t.Fatal("unverified universe variant created")
	}

	var pending int

	if err := db.QueryRow(`
        SELECT COUNT(*)
        FROM character_references
        WHERE status = 'pending'
          AND verification = 'unverified'
    `).Scan(&pending); err != nil {
		t.Fatal(err)
	}

	if pending != 1 {
		t.Fatalf("unexpected pending references: %d", pending)
	}

	t.Log("Import, deduplication, omnibus isolation,")
	t.Log("metadata refresh and stale revision protection passed.")
}
