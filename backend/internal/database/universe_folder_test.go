package database

import (
	"path/filepath"
	"testing"
)

// TestCollectionFolderClassification verifies conservative
// top-level folder classification.
func TestCollectionFolderClassification(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{
			"Marvel omnibus",
			"Marvel Omnibus/Alpha Flight/book.cbz",
			"marvel",
		},
		{
			"Transformers collection",
			"Transformers Collection (1984-2025)/IDW/book.cbr",
			"transformers",
		},
		{
			"Windows separators",
			`Transformers Collection (1984-2025)\IDW\book.cbz`,
			"transformers",
		},
		{
			"Publisher inside franchise",
			"Transformers Collection/Marvel/book.cbz",
			"transformers",
		},
		{
			"Case insensitive",
			"MARVEL OMNIBUS/book.cbz",
			"marvel",
		},
		{
			"Different years",
			"Transformers Collection (2000-2026)/book.cbz",
			"transformers",
		},
		{
			"Nested publisher",
			"Other/Marvel Omnibus/book.cbz",
			"",
		},
		{
			"Ambiguous directory",
			"Marvel and DC/book.cbz",
			"",
		},
		{
			"Filename alone",
			"Transformers.cbz",
			"",
		},
		{
			"Traversal",
			"Marvel Omnibus/../Other/book.cbz",
			"",
		},
		{
			"Absolute path",
			"/Marvel Omnibus/book.cbz",
			"",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyCollectionFolder(tc.path)

			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected classification: %+v", got)
				}
				return
			}

			if len(got) != 1 ||
				got[0].UniverseID != tc.want ||
				got[0].Evidence != "collection_folder" {
				t.Fatalf("unexpected classification: %+v", got)
			}
		})
	}
}

// TestCollectionFolderStartup verifies classification of
// metadata-free archives through actual database startup.
func TestCollectionFolderStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "folder.db")

	db, err := Open(path)

	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if db != nil {
			db.Close()
		}
	}()

	startupIntegrationBook(t, db)

	_, err = db.Exec(`
UPDATE books
SET relative_path =
    'Marvel Omnibus/Example/example.cbz'
WHERE id = 'startup-fixture';

DELETE FROM comic_universe_state
WHERE book_id = 'startup-fixture';
`)

	if err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)

	if err != nil {
		t.Fatal(err)
	}

	var universe, evidence string

	err = db.QueryRow(`
SELECT universe_id, evidence
FROM comic_universe_memberships
WHERE book_id = 'startup-fixture'
  AND source = 'automatic'
`).Scan(&universe, &evidence)

	if err != nil ||
		universe != "marvel" ||
		evidence != "collection_folder" {
		t.Fatalf(
			"folder classification: %s %s %v",
			universe, evidence, err,
		)
	}
}
