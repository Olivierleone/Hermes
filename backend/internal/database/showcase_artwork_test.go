package database

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestShowcaseArtworkPersistence(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
PRAGMA foreign_keys = ON;

CREATE TABLE books (
    id TEXT PRIMARY KEY,
    available INTEGER NOT NULL,
    modified INTEGER NOT NULL,
    size INTEGER NOT NULL
);

INSERT INTO books VALUES ('book-1', 1, 100, 200);
INSERT INTO books VALUES ('book-2', 1, 100, 200);
`)
	if err != nil {
		t.Fatal(err)
	}

	if err := migrateShowcaseArtwork(db); err != nil {
		t.Fatal(err)
	}

	// Migration must be safe to run again.
	if err := migrateShowcaseArtwork(db); err != nil {
		t.Fatal(err)
	}

	base := ShowcaseArtwork{
		BookID:         "book-1",
		Surface:        "front",
		Source:         "archive",
		SourcePage:     1,
		Width:          1,
		Height:         1,
		ArtworkKey:     strings.Repeat("a", 64),
		SourceModified: 100,
		SourceSize:     200,
	}

	save := func(a ShowcaseArtwork) {
		t.Helper()
		if err := SaveShowcaseArtwork(db, a); err != nil {
			t.Fatal(err)
		}
	}

	list := func(id string) []ShowcaseArtwork {
		t.Helper()
		items, err := ListShowcaseArtwork(db, id)
		if err != nil {
			t.Fatal(err)
		}
		return items
	}

	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("independent surfaces", func(t *testing.T) {
		save(base)

		spine := base
		spine.Surface = "spine"
		spine.X = 0.45
		spine.Width = 0.1
		spine.ArtworkKey = strings.Repeat("b", 64)
		save(spine)

		back := base
		back.Surface = "back"
		back.SourcePage = 900
		back.ArtworkKey = strings.Repeat("c", 64)
		save(back)

		items := list("book-1")

		if len(items) != 3 {
			t.Fatalf("expected 3 surfaces, got %d", len(items))
		}

		if items[0].Surface != "front" ||
			items[1].Surface != "spine" ||
			items[2].Surface != "back" {
			t.Fatal("unexpected surface order")
		}

		if items[1].Width != 0.1 || items[1].X != 0.45 {
			t.Fatal("spine crop was not preserved")
		}
	})

	t.Run("independent revisions", func(t *testing.T) {
		spine := base
		spine.Surface = "spine"
		spine.ArtworkKey = strings.Repeat("d", 64)
		save(spine)

		items := list("book-1")

		if items[0].Revision != 1 ||
			items[1].Revision != 2 ||
			items[2].Revision != 1 {
			t.Fatal("surface revisions are not independent")
		}
	})

	t.Run("book isolation", func(t *testing.T) {
		if len(list("book-2")) != 0 {
			t.Fatal("artwork leaked between books")
		}
	})

	t.Run("invalid assignments", func(t *testing.T) {
		cases := []ShowcaseArtwork{}

		invalid := base
		invalid.Surface = "unknown"
		cases = append(cases, invalid)

		invalid = base
		invalid.Width = 2
		cases = append(cases, invalid)

		invalid = base
		invalid.X = math.NaN()
		cases = append(cases, invalid)

		invalid = base
		invalid.ArtworkKey = "../invalid"
		cases = append(cases, invalid)

		invalid = base
		invalid.SourcePage = 0
		cases = append(cases, invalid)

		invalid = base
		invalid.Source = "upload"
		invalid.OriginalKey = ""
		cases = append(cases, invalid)

		for i, item := range cases {
			if err := SaveShowcaseArtwork(db, item); err == nil {
				t.Fatalf("invalid assignment %d accepted", i)
			}
		}
	})

	t.Run("missing book rejected", func(t *testing.T) {
		missing := base
		missing.BookID = "missing"

		if err := SaveShowcaseArtwork(db, missing); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected missing book error, got %v", err)
		}
	})

	t.Run("unavailable book hidden", func(t *testing.T) {
		exec("UPDATE books SET available = 0 WHERE id = 'book-1'")

		if len(list("book-1")) != 0 {
			t.Fatal("unavailable book artwork exposed")
		}

		if err := SaveShowcaseArtwork(db, base); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("unavailable book accepted: %v", err)
		}

		exec("UPDATE books SET available = 1 WHERE id = 'book-1'")
	})

	t.Run("uploaded artwork survives archive replacement", func(t *testing.T) {
		spine := base
		spine.Surface = "spine"
		spine.Source = "upload"
		spine.OriginalKey = strings.Repeat("e", 64)
		save(spine)

		exec("UPDATE books SET modified = 101 WHERE id = 'book-1'")

		items := list("book-1")

		if len(items) != 1 || items[0].Surface != "spine" {
			t.Fatal("archive fingerprint invalidation failed")
		}

		if err := SaveShowcaseArtwork(db, base); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("stale archive assignment accepted: %v", err)
		}
	})

	t.Run("reset one surface", func(t *testing.T) {
		exec("UPDATE books SET modified = 100 WHERE id = 'book-1'")

		if err := ResetShowcaseArtwork(db, "book-1", "spine"); err != nil {
			t.Fatal(err)
		}

		items := list("book-1")

		if len(items) != 2 ||
			items[0].Surface != "front" ||
			items[1].Surface != "back" {
			t.Fatal("reset affected unrelated surfaces")
		}
	})

	t.Run("book deletion cascades", func(t *testing.T) {
		exec("DELETE FROM books WHERE id = 'book-1'")

		var count int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM book_showcase_artwork",
		).Scan(&count)

		if err != nil {
			t.Fatal(err)
		}

		if count != 0 {
			t.Fatal("orphaned showcase artwork records")
		}
	})
}

func TestShowcaseVerifiedReset(t *testing.T) {
	cases := []struct {
		name     string
		bookID   string
		surface  string
		modified int64
		size     int64
		update   string
		wantErr  bool
		conflict bool
		removed  bool
	}{
		{
			name:   "matching fingerprint",
			bookID: "book-1", surface: "spine",
			modified: 100, size: 200,
			removed: true,
		},
		{
			name:   "stale modification rejected",
			bookID: "book-1", surface: "spine",
			modified: 100, size: 200,
			update:  "UPDATE books SET modified = 101",
			wantErr: true, conflict: true,
		},
		{
			name:   "stale size rejected",
			bookID: "book-1", surface: "spine",
			modified: 100, size: 200,
			update:  "UPDATE books SET size = 201",
			wantErr: true, conflict: true,
		},
		{
			name:   "unavailable book rejected",
			bookID: "book-1", surface: "spine",
			modified: 100, size: 200,
			update:  "UPDATE books SET available = 0",
			wantErr: true, conflict: true,
		},
		{
			name:   "missing book rejected",
			bookID: "missing", surface: "spine",
			modified: 100, size: 200,
			wantErr: true, conflict: true,
		},
		{
			name:   "invalid surface rejected",
			bookID: "book-1", surface: "unknown",
			modified: 100, size: 200,
			wantErr: true,
		},
		{
			name:   "invalid size rejected",
			bookID: "book-1", surface: "spine",
			modified: 100, size: -1,
			wantErr: true,
		},
		{
			name:   "absent surface is idempotent",
			bookID: "book-1", surface: "back",
			modified: 100, size: 200,
		},
		{
			name:   "stale absent surface rejected",
			bookID: "book-1", surface: "back",
			modified: 99, size: 200,
			wantErr: true, conflict: true,
		},
		{
			name:   "uploaded artwork reset after replacement",
			bookID: "book-1", surface: "spine",
			modified: 101, size: 200,
			update:  "UPDATE books SET modified = 101",
			removed: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := sql.Open("sqlite", ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			db.SetMaxOpenConns(1)

			_, err = db.Exec(`
PRAGMA foreign_keys = ON;

CREATE TABLE books (
    id TEXT PRIMARY KEY,
    available INTEGER NOT NULL,
    modified INTEGER NOT NULL,
    size INTEGER NOT NULL
);

INSERT INTO books VALUES ('book-1', 1, 100, 200);
`)
			if err != nil {
				t.Fatal(err)
			}

			if err := migrateShowcaseArtwork(db); err != nil {
				t.Fatal(err)
			}

			base := ShowcaseArtwork{
				BookID:         "book-1",
				Surface:        "spine",
				Source:         "upload",
				SourcePage:     1,
				Width:          1,
				Height:         1,
				ArtworkKey:     strings.Repeat("a", 64),
				OriginalKey:    strings.Repeat("b", 64),
				SourceModified: 100,
				SourceSize:     200,
			}

			if err := SaveShowcaseArtwork(db, base); err != nil {
				t.Fatal(err)
			}

			front := base
			front.Surface = "front"

			if err := SaveShowcaseArtwork(db, front); err != nil {
				t.Fatal(err)
			}

			if tc.update != "" {
				if _, err := db.Exec(tc.update); err != nil {
					t.Fatal(err)
				}
			}

			err = ResetShowcaseArtworkVerified(
				db, tc.bookID, tc.surface,
				tc.modified, tc.size,
			)

			if (err != nil) != tc.wantErr {
				t.Fatalf("unexpected reset result: %v", err)
			}

			if tc.conflict && !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("expected fingerprint conflict: %v", err)
			}

			var count int

			err = db.QueryRow(`
SELECT COUNT(*) FROM book_showcase_artwork
WHERE book_id = 'book-1' AND surface = 'spine'
`).Scan(&count)

			if err != nil {
				t.Fatal(err)
			}

			expected := 1
			if tc.removed {
				expected = 0
			}

			if count != expected {
				t.Fatalf(
					"expected %d spine rows, got %d",
					expected, count,
				)
			}

			err = db.QueryRow(`
SELECT COUNT(*) FROM book_showcase_artwork
WHERE book_id = 'book-1' AND surface = 'front'
`).Scan(&count)

			if err != nil || count != 1 {
				t.Fatalf(
					"unrelated surface affected: %d, %v",
					count, err,
				)
			}
		})
	}
}
