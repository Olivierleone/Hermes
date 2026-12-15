package api

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/auth"
	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

func TestAuthenticatedOriginalPageAndCachedCover(t *testing.T) {
	_, db, book := newCoverStatusTestServer(t)
	var original bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	img.Set(3, 4, color.RGBA{R: 180, G: 90, B: 40, A: 255})
	if err := png.Encode(&original, img); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(book.Path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	entry, err := writer.Create("001.png")
	if err != nil {
		t.Fatal(err)
	}
	entry.Write(original.Bytes())
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	file.Close()
	info, err := os.Stat(book.Path)
	if err != nil {
		t.Fatal(err)
	}
	book.Size = info.Size()
	book.Modified = info.ModTime().UnixNano()
	if _, err := db.Exec(`UPDATE books SET size=?,modified=?,page_count=1 WHERE id=?`, book.Size, book.Modified, book.ID); err != nil {
		t.Fatal(err)
	}
	if err := database.CreateFirstAdministrator(db, "owner", "owner", "fixture"); err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.NewSession(db, "owner", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")
	mux := http.NewServeMux()
	handler := New(db)
	handler.Register(mux)

	t.Cleanup(func() {
		if err := handler.cache.Close(); err != nil {
			t.Error(err)
		}
	})

	request := func(path, expected string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(&http.Cookie{Name: "__Host-hermes", Value: token})
		r.Header.Set("X-Hermes-Account", expected)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	page := request("/api/books/"+book.ID+"/page/1", "owner")
	if page.Code != 200 || sha256.Sum256(page.Body.Bytes()) != sha256.Sum256(original.Bytes()) {
		t.Fatalf("original page changed or unavailable: %d", page.Code)
	}
	coverPath := thumbnail.CoverPath(book.ID, book.Modified, book.Size)
	if err := os.MkdirAll(filepath.Dir(coverPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(coverPath, []byte("synthetic cached artwork"), 0600); err != nil {
		t.Fatal(err)
	}
	cover := request("/api/books/"+book.ID+"/cover", "owner")
	if cover.Code != 200 || cover.Body.String() != "synthetic cached artwork" {
		t.Fatal("authenticated cover delivery changed")
	}
	if w := request("/api/books", "other-account"); w.Code != 401 {
		t.Fatal("stale tab account accepted")
	}
	if err := auth.RevokeSession(db, token); err != nil {
		t.Fatal(err)
	}
	if w := request("/api/books/"+book.ID+"/cover", "owner"); w.Code != 401 {
		t.Fatal("cached cover accessible after logout")
	}
}
