package api

import (
	"bytes"
	"encoding/json"
	"hermes/internal/auth"
	"hermes/internal/database"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestJourneyAuthorization(t *testing.T) {
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")
	db, err := database.Open(filepath.Join(t.TempDir(), "fixture.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES('a','alpha','fixture','reader'),('b','beta','fixture','reader'); INSERT INTO catalog_sources(id,name,reference) VALUES('fixture','Fixture','fixture'); INSERT INTO catalog_reading_lists(id,source_id,source_path,name,entry_count) VALUES(1,'fixture','fixture','Fixture',1); INSERT INTO catalog_comics(id,identity_hash,series_name,issue_number,match_key,reference_json) VALUES(1,'one','Synthetic','1','one','{"series":"Synthetic","number":"1"}'); INSERT INTO catalog_reading_entries(list_id,position,comic_id) VALUES(1,1,1);`)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.NewSession(db, "a", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := auth.NewSession(db, "b", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	New(db).Register(mux)
	request := func(method, path, body, session string, csrf bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		r.Header.Set("Origin", "https://hermes.test")
		r.Header.Set("Content-Type", "application/json")
		if csrf {
			r.Header.Set("X-Hermes-CSRF", auth.SessionCSRF(session))
		}
		if session != "" {
			r.AddCookie(&http.Cookie{Name: "__Host-hermes", Value: session})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := request("GET", "/api/issues/one/cover", "", "", false); w.Code != 401 {
		t.Fatal("public issue cover", w.Code)
	}
	if w := request("POST", "/api/catalog/orders/1/journey", "{}", token, false); w.Code != 403 {
		t.Fatal("missing CSRF", w.Code)
	}
	w := request("POST", "/api/catalog/orders/1/journey", "{}", token, true)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var started struct {
		ID string `json:"id"`
	}
	json.Unmarshal(w.Body.Bytes(), &started)
	w = request("GET", "/api/journeys/"+started.ID, "", token, false)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var j database.Journey
	json.Unmarshal(w.Body.Bytes(), &j)
	if w = request("GET", "/api/journeys/"+started.ID, "", other, false); w.Code != 404 {
		t.Fatal("cross-account journey", w.Code)
	}
	body := `{"stepId":"` + j.Steps[0].ID + `","action":"complete"}`
	if w = request("PUT", "/api/journeys/"+started.ID+"/state", body, other, true); w.Code != 404 {
		t.Fatal("cross-account write", w.Code)
	}
	if w = request("PUT", "/api/journeys/"+started.ID+"/state", body, token, true); w.Code != 200 {
		t.Fatal("reader progress denied", w.Code)
	}
	if w = request("PUT", "/api/issues/one/segments", "{}", token, true); w.Code != 403 {
		t.Fatal("reader editorial mutation", w.Code)
	}
	if w = request("PUT", "/api/issues/one/cover", "{}", token, true); w.Code != 403 {
		t.Fatal("reader cover mutation", w.Code)
	}
	if w = request("PUT", "/api/issues/one/cover", "{}", "", false); w.Code != 401 {
		t.Fatal("unauthenticated cover mutation", w.Code)
	}
	if w = request("PUT", "/api/issues/one/artwork", "{}", token, true); w.Code != 403 {
		t.Fatal("reader artwork mutation", w.Code)
	}
	if w = request("GET", "/api/issues/one/cover", "", token, false); w.Code != 404 {
		t.Fatal("invented cover", w.Code)
	}
}

func TestAdministratorCoverSave(t *testing.T) {
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")

	db, err := database.Open(filepath.Join(t.TempDir(), "covers.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
        INSERT INTO users(id,username,password_hash,role)
        VALUES('admin-fixture','administrator','fixture','admin');

        INSERT INTO issue_identities(id,reference_json)
        VALUES('issue','{}');

        INSERT INTO books(
            id,title,path,relative_path,format,
            size,modified,page_count,library_id
        ) VALUES(
            'book','Synthetic omnibus','fixture.cbz',
            'fixture.cbz','cbz',500,1780402234027411174,
            899,'default'
        );
    `)
	if err != nil {
		t.Fatal(err)
	}

	start, end, original := 5, 49, 4

	err = database.SaveIssueSegment(
		t.Context(), db, "issue", database.IssueEdition{
			BookID:           "book",
			Segment:          39,
			PageStart:        &start,
			PageEnd:          &end,
			CoverPage:        &original,
			IdentityEvidence: "manual",
			Modified:         1780402234027411174,
			Size:             500,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	token, _, err := auth.NewSession(db, "admin-fixture", time.Now())
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	New(db).Register(mux)

	request := func(body string, csrf bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(
			"PUT", "/api/issues/issue/cover",
			bytes.NewBufferString(body),
		)
		r.Header.Set("Origin", "https://hermes.test")
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(&http.Cookie{
			Name: "__Host-hermes", Value: token,
		})
		if csrf {
			r.Header.Set("X-Hermes-CSRF", auth.SessionCSRF(token))
		}

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	valid := `{"bookId":"book","segment":39,"coverPage":6,"modified":"1780402234027411174","size":500}`

	if w := request(valid, false); w.Code != 403 {
		t.Fatal("missing CSRF accepted", w.Code)
	}

	if w := request(valid, true); w.Code != 200 {
		t.Fatal("valid cover rejected", w.Code, w.Body.String())
	}

	invalid := `{"bookId":"book","segment":39,"coverPage":7,"modified":"1780402234027411175","size":500}`

	if w := request(invalid, true); w.Code != 400 {
		t.Fatal("incorrect fingerprint accepted", w.Code)
	}

	editions, err := database.GetIssueEditions(
		t.Context(), db, "issue",
	)
	if err != nil || len(editions) != 1 {
		t.Fatal(editions, err)
	}

	e := editions[0]

	if e.CoverPage == nil || *e.CoverPage != 6 {
		t.Fatal("cover not persisted")
	}

	if e.PageStart == nil || *e.PageStart != 5 ||
		e.PageEnd == nil || *e.PageEnd != 49 {
		t.Fatal("reading boundaries changed")
	}
}
