package database

import (
	"path/filepath"
	"testing"
)

func TestCollectionFilterClassification(t *testing.T) {
	db, err := Open(
		filepath.Join(t.TempDir(), "collections.db"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	fixtures := []struct {
		id     string
		title  string
		format string
	}{
		{"regular", "Regular Comic 001", "cbz"},
		{"omnibus", "Avengers Omnibus", "cbz"},
		{"confirmed", "Complete Avengers Collection", "cbz"},
		{"metadata", "Collected Adventures", "cbz"},
		{"stale-metadata", "Old Adventures", "cbz"},
		{"stale-edition", "Old Collection", "cbz"},
		{"both", "Batman Omnibus", "cbz"},
		{"unsupported", "Digital Omnibus", "pdf"},
		{"unavailable", "Unavailable Omnibus", "cbz"},
		{"size-mismatch", "Another Collection", "cbz"},
	}

	for _, fixture := range fixtures {
		_, err := db.Exec(`
            INSERT INTO books(
                id,title,path,relative_path,format,
                size,modified,page_count,library_id
            ) VALUES(?,?,?,?,?,5000,100,200,'default')
        `,
			fixture.id,
			fixture.title,
			fixture.id+"."+fixture.format,
			fixture.id+"."+fixture.format,
			fixture.format,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	year := 2000

	for _, id := range []string{
		"confirmed",
		"stale-edition",
		"both",
		"size-mismatch",
	} {
		err := SaveCollectedEdition(db, CollectedEdition{
			BookID:         id,
			Source:         "fixture",
			Reference:      "fixture-" + id,
			SourceModified: 100,
			SourceSize:     5000,
			Issues: []CollectedIssue{
				{
					Comic: ComicReference{
						Series:     "Avengers",
						Number:     "1",
						NumberKind: "issue",
						Publisher:  "Marvel",
						StartYear:  &year,
					},
				},
			},
		})

		if err != nil {
			t.Fatal(err)
		}
	}

	_, err = db.Exec(`
        INSERT INTO book_metadata(
            book_id,series,source_modified,source_size
        ) VALUES
            ('metadata','Avengers Omnibus',100,5000),
            ('stale-metadata','Avengers Omnibus',99,5000);

        UPDATE books
        SET modified=101
        WHERE id='stale-edition';

        UPDATE books
        SET size=6000
        WHERE id='size-mismatch';

        UPDATE books
        SET available=0
        WHERE id='unavailable';
    `)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		filter   string
		expected []string
	}{
		{
			"all collections",
			"all",
			[]string{
				"omnibus", "confirmed", "metadata", "both",
			},
		},
		{
			"omnibuses",
			"omnibus",
			[]string{"omnibus", "metadata", "both"},
		},
		{
			"confirmed editions",
			"confirmed",
			[]string{"confirmed", "both"},
		},
		{
			"unfiltered",
			"",
			[]string{
				"regular", "omnibus", "confirmed",
				"metadata", "stale-metadata",
				"stale-edition", "both", "unsupported",
				"size-mismatch",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ListBooks(
				db, "", "", 48, 0,
				"", "", tc.filter,
			)
			if err != nil {
				t.Fatal(err)
			}

			if result.Total != len(tc.expected) ||
				len(result.Books) != len(tc.expected) {
				t.Fatalf(
					"Expected %d books, got total=%d count=%d",
					len(tc.expected),
					result.Total,
					len(result.Books),
				)
			}

			expected := map[string]bool{}

			for _, id := range tc.expected {
				expected[id] = true
			}

			for _, book := range result.Books {
				if !expected[book.ID] {
					t.Fatalf(
						"Unexpected or duplicate book: %s",
						book.ID,
					)
				}
				delete(expected, book.ID)
			}

			if len(expected) != 0 {
				t.Fatalf("Missing books: %v", expected)
			}
		})
	}

	t.Run("invalid filter", func(t *testing.T) {
		_, err := ListBooks(
			db, "", "", 48, 0,
			"", "", "invalid",
		)

		if err != ErrCollectionFilter {
			t.Fatalf("Unexpected error: %v", err)
		}
	})

	t.Run("classification does not create identities", func(t *testing.T) {
		var count int

		err := db.QueryRow(
			"SELECT COUNT(*) FROM issue_identities",
		).Scan(&count)

		if err != nil {
			t.Fatal(err)
		}

		if count != 0 {
			t.Fatalf(
				"Classification created %d issue identities",
				count,
			)
		}
	})
}
