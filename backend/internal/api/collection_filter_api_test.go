package api

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestCollectionFilteringAPI(t *testing.T) {
	mux := newLibraryTestServer(t)
	root := t.TempDir()

	configureTestLibrary(t, mux, root)

	names := []string{
		"Amazing Spider-Man 001.cbz",
		"Batman 001.cbz",
		"Avengers Omnibus 01.cbz",
		"Batman Omnibus 01.cbz",
		"X-Men OMNIBUS 01.cbz",
	}

	for _, name := range names {
		if err := os.WriteFile(
			filepath.Join(root, name),
			[]byte("test archive"),
			0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	libraryRequest(
		t, mux, "POST",
		"/api/libraries/default/scan", nil, 200,
	)

	cases := []struct {
		name  string
		query string
		total int
		count int
	}{
		{"unfiltered", "", 5, 5},
		{"all collections", "?collection=all", 3, 3},
		{"omnibuses", "?collection=omnibus", 3, 3},
		{"confirmed only", "?collection=confirmed", 0, 0},
		{"search", "?collection=all&search=Batman", 1, 1},
		{"regular comic excluded", "?collection=all&search=Amazing", 0, 0},
		{"format", "?collection=all&format=cbz", 3, 3},
		{"wrong format", "?collection=all&format=cbr", 0, 0},
		{"unread", "?collection=all&status=unread", 3, 3},
		{"completed", "?collection=all&status=completed", 0, 0},
		{"library", "?collection=all&libraryId=default", 3, 3},
		{"unknown library", "?collection=all&libraryId=missing", 0, 0},
		{"first page", "?collection=all&limit=2&offset=0", 3, 2},
		{"last page", "?collection=all&limit=2&offset=2", 3, 1},
		{"past end", "?collection=all&limit=2&offset=4", 3, 0},
		{"unknown publisher", "?collection=all&publisher=unknown", 3, 3},
		{"missing publisher", "?collection=all&publisher=publisher:nonexistent", 0, 0},
		{"publisher pagination", "?collection=all&publisher=unknown&limit=1&offset=1", 3, 1},
		{"publisher search", "?collection=all&publisher=unknown&search=Batman", 1, 1},
		{"publisher without collection", "?publisher=unknown", 5, 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := requestFilteredBooks(
				t, mux, "/api/books"+tc.query,
			)

			parsed, err := url.Parse("/api/books" + tc.query)
			if err != nil {
				t.Fatal(err)
			}

			if result.Collection != parsed.Query().Get("collection") {
				t.Fatalf(
					"Unexpected collection acknowledgement: %q",
					result.Collection,
				)
			}

			if result.Collection != "" {
				if result.Publisher != parsed.Query().Get("publisher") {
					t.Fatalf(
						"Unexpected publisher acknowledgement: %q",
						result.Publisher,
					)
				}

				if result.Publishers == nil {
					t.Fatal("Missing publisher options")
				}

				expectedCount := 3

				if result.Collection == "confirmed" ||
					parsed.Query().Get("libraryId") == "missing" {
					expectedCount = 0
				}

				options := *result.Publishers

				if expectedCount == 0 {
					if len(options) != 0 {
						t.Fatalf("Unexpected publisher options: %+v", options)
					}
				} else {
					if len(options) != 1 ||
						options[0].Value != "unknown" ||
						options[0].Count != expectedCount {
						t.Fatalf("Incorrect global publisher options: %+v", options)
					}
				}
			} else {
				if result.Publishers != nil || result.Publisher != "" {
					t.Fatal("Ordinary library returned collection publisher fields")
				}
			}

			if result.Total != tc.total ||
				len(result.Books) != tc.count {
				t.Fatalf(
					"Expected total=%d count=%d, got total=%d count=%d",
					tc.total, tc.count,
					result.Total, len(result.Books),
				)
			}
		})
	}

	t.Run("stable pagination", func(t *testing.T) {
		seen := map[string]bool{}

		for offset := 0; offset < 3; offset++ {
			result := requestFilteredBooks(
				t, mux,
				fmt.Sprintf(
					"/api/books?collection=all&limit=1&offset=%d",
					offset,
				),
			)

			if result.Total != 3 || len(result.Books) != 1 {
				t.Fatal("Incorrect page")
			}

			id := result.Books[0].ID

			if seen[id] {
				t.Fatal("Duplicate book across pages")
			}

			seen[id] = true
		}
	})

	t.Run("invalid filter", func(t *testing.T) {
		libraryRequest(
			t, mux, "GET",
			"/api/books?collection=invalid",
			nil, 400,
		)
	})
}
