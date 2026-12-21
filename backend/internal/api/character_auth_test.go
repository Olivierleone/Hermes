package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hermes/internal/auth"
	"hermes/internal/database"
)

func TestCharacterEndpointAuthentication(t *testing.T) {
	db, err := database.Open(filepath.Join(
		t.TempDir(), "character-auth.sqlite",
	))

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	if err := database.CreateFirstAdministrator(
		db, "owner", "owner", "fixture",
	); err != nil {
		t.Fatal(err)
	}

	token, _, err := auth.NewSession(
		db, "owner", time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Setenv(
		"HERMES_PUBLIC_ORIGIN",
		"https://hermes.test",
	)
	t.Setenv("HERMES_DEV_HTTP", "")

	mux := http.NewServeMux()
	handler := New(db)
	handler.Register(mux)

	defer handler.cache.Close()

	paths := []string{
		"/api/characters",
		"/api/characters/1/books",
		"/api/books/missing/characters",
		"/api/books/missing/characters/1/portrait",
		"/api/realities/1/characters",
		"/api/realities/search?franchise=marvel",
		"/api/realities/1/statistics",
	}

	request := func(
		path, cookie, account string,
	) *httptest.ResponseRecorder {
		r := httptest.NewRequest(
			http.MethodGet, path, nil,
		)

		if cookie != "" {
			r.AddCookie(&http.Cookie{
				Name:  "__Host-hermes",
				Value: cookie,
			})
		}

		if account != "" {
			r.Header.Set(
				"X-Hermes-Account", account,
			)
		}

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)

		return w
	}

	for _, path := range paths {
		if w := request(path, "", ""); w.Code != 401 {
			t.Fatalf(
				"anonymous access: %s returned %d",
				path, w.Code,
			)
		}

		if w := request(
			path, token, "other-account",
		); w.Code != 401 {
			t.Fatalf(
				"mismatched account accepted: %s",
				path,
			)
		}
	}

	w := request("/api/characters", token, "owner")

	if w.Code != 200 ||
		!strings.Contains(
			w.Body.String(), `"characters":[]`,
		) {
		t.Fatalf(
			"empty directory unavailable: %d %s",
			w.Code, w.Body.String(),
		)
	}

	w = request(
		"/api/books/missing/characters",
		token, "owner",
	)

	if w.Code != 404 {
		t.Fatalf(
			"missing book returned %d", w.Code,
		)
	}

	w = request(
		"/api/books/missing/characters/1/portrait",
		token, "owner",
	)

	if w.Code != 404 {
		t.Fatalf(
			"missing portrait returned %d", w.Code,
		)
	}

	if err := auth.RevokeSession(
		db, token,
	); err != nil {
		t.Fatal(err)
	}

	for _, path := range paths {
		if w := request(
			path, token, "owner",
		); w.Code != 401 {
			t.Fatalf(
				"revoked session accepted: %s",
				path,
			)
		}
	}

	t.Log("Character and reality search endpoints require authentication.")
	t.Log("Mismatched and revoked sessions rejected.")
	t.Log("Empty directory works without indexing worker.")
	t.Log("Missing book and portrait correctly rejected.")
}
