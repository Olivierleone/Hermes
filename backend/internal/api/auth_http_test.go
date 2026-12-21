package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"hermes/internal/auth"
	"hermes/internal/database"
)

func TestAuthenticatedBoundary(t *testing.T) {
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")
	db, err := database.Open(filepath.Join(t.TempDir(), "fixture.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	hash, err := auth.HashPassword("synthetic-password")
	if err != nil {
		t.Fatal(err)
	}
	if err := database.CreateFirstAdministrator(db, "admin", "owner", hash); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES('reader','reader',?,'reader'); INSERT INTO books(id,title,path,relative_path,format,size,modified,page_count) VALUES('fixture','Fixture','/fixture.cbz','fixture.cbz','cbz',1,1,10)`, hash); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	New(db).Register(mux)
	request := func(method, path string, data any, cookie *http.Cookie, csrf, origin string) *httptest.ResponseRecorder {
		b, _ := json.Marshal(data)
		r := httptest.NewRequest(method, path, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Hermes-CSRF", csrf)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	for _, path := range []string{"/api/books", "/api/books/fixture/page/1", "/api/books/fixture/cover", "/api/books/fixture/artwork", "/api/libraries", "/api/universes", "/api/timelines", "/api/admin/users", "/api/unknown"} {
		if w := request("GET", path, nil, nil, "", ""); w.Code != 401 {
			t.Fatalf("private %s: %d", path, w.Code)
		}
	}
	login := func(name string) (*http.Cookie, string) {
		w := request("POST", "/api/auth/login", map[string]string{"username": name, "password": "synthetic-password"}, nil, "", "https://hermes.test")
		if w.Code != 200 {
			t.Fatalf("login %d %s", w.Code, w.Body)
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
			t.Fatal("insecure cookie")
		}
		var body struct {
			CSRF string `json:"csrf"`
		}
		json.Unmarshal(w.Body.Bytes(), &body)
		return cookies[0], body.CSRF
	}
	admin, ac := login("owner")
	reader, rc := login("reader")

	// Favourites must remain private to the authenticated account.
	favouritePath := "/api/books/fixture/favourite"
	favouriteInput := map[string]bool{"favourite": true}

	if w := request("GET", "/api/favourites", nil, nil, "", ""); w.Code != 401 {
		t.Fatal("anonymous favourites read accepted")
	}

	if w := request("PUT", favouritePath, favouriteInput, nil, "", ""); w.Code != 401 {
		t.Fatal("anonymous favourite write accepted")
	}

	if w := request("PUT", favouritePath, favouriteInput, reader, "", "https://hermes.test"); w.Code != 403 {
		t.Fatal("favourite write without CSRF accepted")
	}

	if w := request("PUT", favouritePath, favouriteInput, reader, rc, "https://evil.test"); w.Code != 403 {
		t.Fatal("foreign favourite origin accepted")
	}

	if w := request("PUT", favouritePath, map[string]any{
		"favourite": true,
		"userId":    "admin",
	}, reader, rc, "https://hermes.test"); w.Code != 400 {
		t.Fatal("client-supplied favourite owner accepted")
	}

	if w := request("PUT", favouritePath, map[string]any{}, reader, rc, "https://hermes.test"); w.Code != 400 {
		t.Fatal("missing favourite status accepted")
	}

	for i := 0; i < 2; i++ {
		if w := request("PUT", favouritePath, favouriteInput, reader, rc, "https://hermes.test"); w.Code != 200 {
			t.Fatalf("reader favourite save: %d %s", w.Code, w.Body)
		}
	}

	checkFavourites := func(cookie *http.Cookie, expected int) {
		t.Helper()

		w := request("GET", "/api/favourites", nil, cookie, "", "")
		var body struct {
			BookIDs []string `json:"bookIds"`
		}

		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil {
			t.Fatalf("favourites response: %d %s", w.Code, w.Body)
		}

		if len(body.BookIDs) != expected {
			t.Fatalf("incorrect favourites: %v", body.BookIDs)
		}

		if expected == 1 && body.BookIDs[0] != "fixture" {
			t.Fatal("incorrect favourite book")
		}

		w = request("GET", "/api/books?status=favourites&limit=48", nil, cookie, "", "")

		var page database.LibraryResult

		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil {
			t.Fatalf("favourites page: %d %s", w.Code, w.Body)
		}

		if page.Total != expected || len(page.Books) != expected {
			t.Fatal("incorrect favourites pagination")
		}

		if expected == 1 && page.Books[0].ID != "fixture" {
			t.Fatal("incorrect favourite page book")
		}
	}

	checkFavourites(reader, 1)
	checkFavourites(admin, 0)

	if w := request("PUT", favouritePath, favouriteInput, admin, ac, "https://hermes.test"); w.Code != 200 {
		t.Fatalf("admin favourite save: %d %s", w.Code, w.Body)
	}

	checkFavourites(admin, 1)

	for i := 0; i < 2; i++ {
		if w := request("PUT", favouritePath, map[string]bool{
			"favourite": false,
		}, reader, rc, "https://hermes.test"); w.Code != 200 {
			t.Fatalf("reader favourite removal: %d %s", w.Code, w.Body)
		}
	}

	checkFavourites(reader, 0)
	checkFavourites(admin, 1)

	if w := request("PUT", "/api/books/missing/favourite", favouriteInput, reader, rc, "https://hermes.test"); w.Code != 404 {
		t.Fatalf("missing favourite book: %d %s", w.Code, w.Body)
	}

	t.Log("FAVOURITES SECURITY AND ACCOUNT ISOLATION: PASS")

	showcasePath := "/api/books/fixture/showcase"

	showcaseInput := map[string]any{
		"sourcePage": 1,
		"crop": map[string]float64{
			"x":      0,
			"y":      0,
			"width":  1,
			"height": 1,
		},
	}

	showcaseRoutes := []struct {
		method string
		path   string
	}{
		{"GET", showcasePath},
		{"GET", showcasePath + "/front/image"},
		{"PUT", showcasePath + "/front"},
		{"POST", showcasePath + "/spine/upload"},
		{"DELETE", showcasePath + "/back"},
	}

	for _, route := range showcaseRoutes {
		w := request(
			route.method, route.path,
			showcaseInput, nil, "", "",
		)

		if w.Code != 401 {
			t.Fatalf(
				"anonymous showcase %s %s: %d",
				route.method, route.path, w.Code,
			)
		}

		if route.method == "GET" {
			continue
		}

		w = request(
			route.method, route.path,
			showcaseInput, reader, rc,
			"https://hermes.test",
		)

		if w.Code != 403 {
			t.Fatalf(
				"reader showcase write accepted: %s %d",
				route.method, w.Code,
			)
		}

		w = request(
			route.method, route.path,
			showcaseInput, admin, "",
			"https://hermes.test",
		)

		if w.Code != 403 {
			t.Fatalf(
				"showcase write without CSRF: %s %d",
				route.method, w.Code,
			)
		}

		w = request(
			route.method, route.path,
			showcaseInput, admin, ac,
			"https://evil.test",
		)

		if w.Code != 403 {
			t.Fatalf(
				"foreign showcase origin accepted: %s %d",
				route.method, w.Code,
			)
		}
	}

	if w := request(
		"PUT", showcasePath+"/unknown",
		showcaseInput, admin, ac,
		"https://hermes.test",
	); w.Code != 400 {
		t.Fatalf("invalid showcase surface: %d", w.Code)
	}

	if w := request(
		"PUT", showcasePath+"/front",
		map[string]any{
			"sourcePage": 0,
			"crop":       showcaseInput["crop"],
		},
		admin, ac, "https://hermes.test",
	); w.Code != 400 {
		t.Fatalf("invalid showcase page: %d", w.Code)
	}

	if w := request(
		"PUT", showcasePath+"/front",
		map[string]any{
			"sourcePage": 1,
			"crop": map[string]float64{
				"width":  2,
				"height": 1,
			},
		},
		admin, ac, "https://hermes.test",
	); w.Code != 400 {
		t.Fatalf("invalid showcase crop: %d", w.Code)
	}

	if w := request(
		"PUT", "/api/books/missing/showcase/front",
		showcaseInput, admin, ac,
		"https://hermes.test",
	); w.Code != 404 {
		t.Fatalf("missing showcase book: %d", w.Code)
	}

	t.Log("SHOWCASE ARTWORK SECURITY: PASS")
	if w := request("POST", "/api/admin/users", map[string]string{"username": "new-reader", "password": "synthetic-password", "role": "reader"}, admin, ac, "https://hermes.test"); w.Code != 201 {
		t.Fatalf("account creation %d %s", w.Code, w.Body)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM user_reading_progress p JOIN users u ON u.id=p.user_id WHERE u.username='new-reader'`).Scan(&count); err != nil || count != 0 {
		t.Fatal("new account inherited progress")
	}
	if w := request("PUT", "/api/account/preferences", map[string]string{"hermes.appearance.theme.v1": "midnight"}, reader, rc, "https://hermes.test"); w.Code != 200 {
		t.Fatal("preferences not saved")
	}
	if w := request("GET", "/api/account/preferences", nil, admin, "", ""); w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte("midnight")) {
		t.Fatal("preferences crossed accounts")
	}
	if w := request("PUT", "/api/books/fixture/progress", map[string]any{"currentPage": 5}, reader, "", "https://hermes.test"); w.Code != 403 {
		t.Fatal("missing csrf accepted")
	}
	if w := request("PUT", "/api/books/fixture/progress", map[string]any{"currentPage": 5}, reader, rc, "https://evil.test"); w.Code != 403 {
		t.Fatal("foreign origin accepted")
	}
	if w := request("PUT", "/api/books/fixture/progress", map[string]any{"currentPage": 5}, reader, rc, "https://hermes.test"); w.Code != 200 {
		t.Fatalf("progress %d %s", w.Code, w.Body)
	}
	p, _ := database.GetProgressForUser("reader", db, "fixture")
	if p.CurrentPage != 5 {
		t.Fatal("reader progress missing")
	}
	p, _ = database.GetProgressForUser("admin", db, "fixture")
	if p.CurrentPage != 1 {
		t.Fatal("cross account progress")
	}
	w := request("GET", "/api/books", nil, admin, "", "")
	if w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte(`"currentPage":5`)) {
		t.Fatalf("list isolation %d %s", w.Code, w.Body)
	}
	for _, path := range []string{"/api/admin/users", "/api/covers/status"} {
		if w := request("GET", path, nil, reader, "", ""); w.Code != 403 {
			t.Fatalf("reader admin access %s", path)
		}
	}
	if w := request("POST", "/api/universes", map[string]string{}, reader, rc, "https://hermes.test"); w.Code != 403 {
		t.Fatal("reader shared edit")
	}
	if w := request("PUT", "/api/admin/users/admin", map[string]any{"role": "reader", "disabled": false}, admin, ac, "https://hermes.test"); w.Code != 409 {
		t.Fatal("last admin demotion accepted")
	}
	if w := request("POST", "/api/auth/logout", nil, reader, rc, "https://hermes.test"); w.Code != 200 {
		t.Fatal("logout failed")
	}
	if w := request("GET", "/api/books", nil, reader, "", ""); w.Code != 401 {
		t.Fatal("revoked cookie accepted")
	}
	for i := 0; i < 12; i++ {
		w = request("POST", "/api/auth/login", map[string]string{"username": "absent", "password": "synthetic-password"}, nil, "", "https://hermes.test")
	}
	if w.Code != 429 {
		t.Fatal("rate limit missing")
	}
}
