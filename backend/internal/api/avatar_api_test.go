package api

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/auth"
	"hermes/internal/database"
)

func TestProfilePictureSecurity(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "avatar.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.CreateFirstAdministrator(db, "owner", "owner", "fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES('reader','reader','fixture','reader')`); err != nil {
		t.Fatal(err)
	}
	owner, oc, err := auth.NewSession(db, "owner", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	reader, rc, err := auth.NewSession(db, "reader", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")
	mux := http.NewServeMux()
	New(db).Register(mux)
	request := func(method, path, token, csrf, kind string, data []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewReader(data))
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "__Host-hermes", Value: token})
		}
		r.Header.Set("Origin", "https://hermes.test")
		r.Header.Set("X-Hermes-CSRF", csrf)
		r.Header.Set("Content-Type", kind)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	var small bytes.Buffer
	if err := png.Encode(&small, image.NewRGBA(image.Rect(0, 0, 40, 60))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, token, csrf, kind string
		body                    []byte
		status                  int
	}{
		{"anonymous", "", "", "image/png", small.Bytes(), 401},
		{"csrf", reader, "", "image/png", small.Bytes(), 403},
		{"svg", reader, rc, "image/svg+xml", []byte(`<svg onload="alert(1)"/>`), 415},
		{"spoofed", reader, rc, "image/png", []byte("<html>payload</html>"), 400},
		{"mime mismatch", reader, rc, "image/jpeg", small.Bytes(), 400},
		{"truncated", reader, rc, "image/png", small.Bytes()[:40], 400},
		{"oversized", reader, rc, "image/png", make([]byte, avatarUploadLimit+1), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := request("PUT", "/api/account/avatar", tc.token, tc.csrf, tc.kind, tc.body)
			if w.Code != tc.status {
				t.Fatalf("got %d want %d", w.Code, tc.status)
			}
		})
	}
	var wide bytes.Buffer
	png.Encode(&wide, image.NewRGBA(image.Rect(0, 0, 2049, 1)))
	if w := request("PUT", "/api/account/avatar", reader, rc, "image/png", wide.Bytes()); w.Code != 400 {
		t.Fatal("excessive dimensions accepted")
	}
	payload := append(append([]byte{}, small.Bytes()...), []byte("private trailing metadata")...)
	if w := request("PUT", "/api/account/avatar?userId=owner", reader, rc, "image/png", payload); w.Code != 204 {
		t.Fatalf("valid upload %d %s", w.Code, w.Body)
	}
	w := request("GET", "/api/account/avatar", reader, "", "", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" || w.Header().Get("Cache-Control") != "no-store" || bytes.Contains(w.Body.Bytes(), []byte("private trailing metadata")) {
		t.Fatal("unsafe avatar output")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(w.Body.Bytes()))
	if err != nil || format != "jpeg" || config.Width != 256 || config.Height != 256 {
		t.Fatal("avatar not normalized")
	}
	if w := request("GET", "/api/account/avatar", owner, "", "", nil); w.Code != 404 {
		t.Fatal("upload crossed accounts")
	}
	if w := request("PUT", "/api/admin/users/owner/avatar", reader, rc, "image/png", small.Bytes()); w.Code != 403 {
		t.Fatal("reader administrative access")
	}
	if w := request("DELETE", "/api/account/avatar", owner, oc, "", nil); w.Code != 204 {
		t.Fatal("owner removal failed")
	}
	if w := request("GET", "/api/account/avatar", reader, "", "", nil); w.Code != 200 {
		t.Fatal("removal crossed accounts")
	}
	if w := request("DELETE", "/api/account/avatar", reader, rc, "", nil); w.Code != 204 {
		t.Fatal("remove failed")
	}
	if w := request("GET", "/api/account/avatar", reader, "", "", nil); w.Code != 404 {
		t.Fatal("removed avatar still served")
	}
}
