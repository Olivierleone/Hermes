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
	if w = request("PUT", "/api/issues/one/artwork", "{}", token, true); w.Code != 403 {
		t.Fatal("reader artwork mutation", w.Code)
	}
	if w = request("GET", "/api/issues/one/cover", "", token, false); w.Code != 404 {
		t.Fatal("invented cover", w.Code)
	}
}
