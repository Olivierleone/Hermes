package database

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestCollectionPublishers(t *testing.T) {
	db, err := Open(
		filepath.Join(t.TempDir(), "publishers.db"),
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
		{"a", "Alpha Omnibus", "cbz"},
		{"b", "Beta Omnibus", "cbz"},
		{"c", "Charlie Omnibus", "cbz"},
		{"d", "Delta Omnibus", "cbz"},
		{"e", "Echo Omnibus", "cbz"},
		{"f", "Foxtrot Omnibus", "cbz"},
		{"g", "Golf Omnibus", "cbz"},
		{"h", "Hotel Omnibus", "cbz"},
		{"regular", "Regular Comic", "cbz"},
		{"unsupported", "Digital Omnibus", "pdf"},
		{"unavailable", "Unavailable Omnibus", "cbz"},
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

	_, err = db.Exec(`
        INSERT INTO book_metadata(
            book_id,publisher,source_modified,source_size
        ) VALUES
            ('a','Marvel',100,5000),
            ('b','marvel',100,5000),
            ('c','DC',100,5000),
            ('d','IDW',99,5000),
            ('e','Marvel',100,5000),
            ('f','DC',100,4999),
            ('g','Marvel',99,5000),
            ('regular','Image',100,5000),
            ('unsupported','Dark Horse',100,5000),
            ('unavailable','Boom',100,5000);

        INSERT INTO book_metadata_overrides(
            book_id,publisher
        ) VALUES
            ('c',' IDW '),
            ('e',''),
            ('g','DC');

        UPDATE books
        SET available=0
        WHERE id='unavailable';
    `)

	if err != nil {
		t.Fatal(err)
	}

	t.Run("publisher options", func(t *testing.T) {
		actual, err := ListCollectionPublishers(
			db, "all", "",
		)
		if err != nil {
			t.Fatal(err)
		}

		expected := []CollectionPublisher{
			{"publisher:dc", "DC", 1},
			{"publisher:idw", "IDW", 1},
			{"publisher:marvel", "Marvel", 2},
			{"unknown", "Unknown publisher", 4},
		}

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf(
				"Unexpected publishers: %+v",
				actual,
			)
		}
	})

	cases := []struct {
		name      string
		publisher string
		expected  []string
	}{
		{
			"all publishers",
			"",
			[]string{"a", "b", "c", "d", "e", "f", "g", "h"},
		},
		{
			"case insensitive grouping",
			"publisher:marvel",
			[]string{"a", "b"},
		},
		{
			"manual override priority",
			"publisher:idw",
			[]string{"c"},
		},
		{
			"override survives stale metadata",
			"publisher:dc",
			[]string{"g"},
		},
		{
			"missing stale and cleared metadata",
			"unknown",
			[]string{"d", "e", "f", "h"},
		},
		{
			"unknown publisher name",
			"publisher:nonexistent",
			[]string{},
		},
		{
			"parameterized input",
			"publisher:' OR 1=1 --",
			[]string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ListBooks(
				db, "", "", 48, 0,
				"", "", "all", tc.publisher,
			)
			if err != nil {
				t.Fatal(err)
			}

			actual := make([]string, 0)

			for _, book := range result.Books {
				actual = append(actual, book.ID)
			}

			if result.Total != len(tc.expected) ||
				!reflect.DeepEqual(actual, tc.expected) {
				t.Fatalf(
					"Expected %v, got %v total=%d",
					tc.expected, actual, result.Total,
				)
			}
		})
	}

	t.Run("filter before pagination", func(t *testing.T) {
		expected := []string{"d", "e", "f", "h"}

		for offset, id := range expected {
			result, err := ListBooks(
				db, "", "", 1, offset,
				"", "", "all", "unknown",
			)

			if err != nil {
				t.Fatal(err)
			}

			if result.Total != 4 ||
				len(result.Books) != 1 ||
				result.Books[0].ID != id {
				t.Fatalf(
					"Incorrect filtered page at offset %d: %+v",
					offset, result,
				)
			}
		}
	})

	t.Run("combined search and status", func(t *testing.T) {
		result, err := ListBooks(
			db, "Beta", "", 48, 0,
			"unread", "default", "all",
			"publisher:marvel",
		)
		if err != nil {
			t.Fatal(err)
		}

		if result.Total != 1 ||
			len(result.Books) != 1 ||
			result.Books[0].ID != "b" {
			t.Fatalf("Incorrect combined filter: %+v", result)
		}
	})

	t.Run("publisher options respect library", func(t *testing.T) {
		result, err := ListCollectionPublishers(
			db, "all", "missing",
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(result) != 0 {
			t.Fatalf("Unexpected publishers: %+v", result)
		}
	})

	t.Run("publisher options respect collection type", func(t *testing.T) {
		result, err := ListCollectionPublishers(
			db, "confirmed", "",
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(result) != 0 {
			t.Fatalf("Unexpected publishers: %+v", result)
		}
	})

	t.Run("ordinary library remains unchanged", func(t *testing.T) {
		result, err := ListBooks(
			db, "", "", 48, 0,
			"", "", "", "publisher:marvel",
		)

		if err != nil {
			t.Fatal(err)
		}

		if result.Total != 10 {
			t.Fatalf("Ordinary library changed: %+v", result)
		}
	})

	t.Run("publisher browsing creates no identities", func(t *testing.T) {
		var count int

		err := db.QueryRow(
			"SELECT COUNT(*) FROM issue_identities",
		).Scan(&count)

		if err != nil {
			t.Fatal(err)
		}

		if count != 0 {
			t.Fatalf("Unexpected issue identities: %d", count)
		}
	})
}
