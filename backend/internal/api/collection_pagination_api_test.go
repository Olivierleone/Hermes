package api

import (
	"encoding/json"
	"hermes/internal/auth"
	"hermes/internal/database"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestCollectionPaginationAPI(t *testing.T) {
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")

	db, err := database.Open(
		filepath.Join(t.TempDir(), "pagination.db"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
        INSERT INTO users(id,username,password_hash,role)
        VALUES('reader','reader','fixture','reader');

        INSERT INTO books(
            id,title,path,relative_path,format,
            size,modified,page_count,library_id
        ) VALUES(
            'omnibus','Synthetic omnibus','fixture.cbz',
            'fixture.cbz','cbz',5000,100,2000,'default'
        );
    `)
	if err != nil {
		t.Fatal(err)
	}

	year := 2000

	collection := database.CollectedEdition{
		BookID:         "omnibus",
		Source:         "fixture",
		Reference:      "pagination-api-fixture",
		SourceModified: 100,
		SourceSize:     5000,
		Issues:         []database.CollectedIssue{},
	}

	for number := 96; number >= 1; number-- {
		collection.Issues = append(
			collection.Issues,
			database.CollectedIssue{
				Comic: database.ComicReference{
					Series:     "Ultimate Spider-Man",
					Number:     strconv.Itoa(number),
					NumberKind: "issue",
					Publisher:  "Marvel",
					StartYear:  &year,
				},
			},
		)
	}

	if err := database.SaveCollectedEdition(db, collection); err != nil {
		t.Fatal(err)
	}

	token, _, err := auth.NewSession(db, "reader", time.Now())
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	New(db).Register(mux)

	request := func(query, session string, csrf bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(
			"POST",
			"/api/books/omnibus/issues/prepare"+query,
			nil,
		)

		r.Header.Set("Origin", "https://hermes.test")

		if session != "" {
			r.AddCookie(&http.Cookie{
				Name:  "__Host-hermes",
				Value: session,
			})
		}

		if csrf {
			r.Header.Set(
				"X-Hermes-CSRF",
				auth.SessionCSRF(session),
			)
		}

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	verifyPage := func(t *testing.T, query string, first, count, total int) {
		t.Helper()

		w := request(query, token, true)

		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}

		if actual := w.Header().Get("X-Hermes-Total-Issues"); actual != strconv.Itoa(total) {
			t.Fatalf("total header: got %q, want %d", actual, total)
		}

		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("collection response is cacheable")
		}

		var page []database.JourneyStep

		if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
			t.Fatal("JSON array contract broken", err)
		}

		if page == nil || len(page) != count {
			t.Fatalf("got %d issues, want %d", len(page), count)
		}

		for i, step := range page {
			number := first + i

			if step.Comic.Number != strconv.Itoa(number) {
				t.Fatal("incorrect global issue order")
			}

			if step.Position != 97-number {
				t.Fatal("original catalog position changed")
			}

			if step.IssueID == "" {
				t.Fatal("missing issue identity")
			}
		}
	}

	t.Run("anonymous_denied", func(t *testing.T) {
		w := request("", "", false)

		if w.Code != 401 {
			t.Fatal(w.Code)
		}

		if w.Header().Get("X-Hermes-Total-Issues") != "" {
			t.Fatal("collection metadata leaked")
		}
	})

	t.Run("csrf_required", func(t *testing.T) {
		w := request("", token, false)

		if w.Code != 403 {
			t.Fatal(w.Code)
		}

		if w.Header().Get("X-Hermes-Total-Issues") != "" {
			t.Fatal("collection metadata leaked")
		}
	})

	t.Run("first_page", func(t *testing.T) {
		verifyPage(t, "", 1, 48, 96)
	})

	t.Run("exact_final_page", func(t *testing.T) {
		verifyPage(t, "?offset=48", 49, 48, 96)
	})

	t.Run("past_final_page", func(t *testing.T) {
		verifyPage(t, "?offset=96", 0, 0, 96)
	})

	t.Run("large_offset", func(t *testing.T) {
		verifyPage(t, "?offset=10000", 0, 0, 96)
	})

	t.Run("negative_offset", func(t *testing.T) {
		w := request("?offset=-1", token, true)

		if w.Code != 400 {
			t.Fatal(w.Code)
		}

		if w.Header().Get("X-Hermes-Total-Issues") != "" {
			t.Fatal("invalid request returned pagination metadata")
		}
	})

	t.Run("invalid_offset", func(t *testing.T) {
		w := request("?offset=abc", token, true)

		if w.Code != 400 {
			t.Fatal(w.Code)
		}
	})

	t.Run("fixed_page_size", func(t *testing.T) {
		verifyPage(t, "?limit=1", 1, 48, 96)
	})

	t.Run("stale_archive", func(t *testing.T) {
		_, err := db.Exec(`
            UPDATE books SET modified=101 WHERE id='omnibus'
        `)
		if err != nil {
			t.Fatal(err)
		}

		verifyPage(t, "", 0, 0, 0)
	})
}
