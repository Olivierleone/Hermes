package api

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"hermes/internal/auth"
	"hermes/internal/database"
	"hermes/internal/omnibus"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

type apiFixtureOCR struct{}

func (apiFixtureOCR) Recognize(_ context.Context, request omnibus.OCRRequest) (omnibus.OCRResult, error) {
	return omnibus.OCRResult{Backend: "fixture", Text: "Synthetic #1", Confidence: 0.75}, nil
}

func TestOmnibusAnalysisSecurityAndNativeProcessing(t *testing.T) {
	_, db, book := newCoverStatusTestServer(t)
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")
	var picture, archive bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 16, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 220, G: 20, B: 20, A: 255})
		}
	}
	if err := png.Encode(&picture, img); err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(&archive)
	page, err := writer.Create("001.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = page.Write(picture.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(book.Path, archive.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(book.Path)
	if err != nil {
		t.Fatal(err)
	}
	book.Size, book.Modified, book.PageCount = info.Size(), info.ModTime().UnixNano(), 1
	if _, err = db.Exec(`UPDATE books SET size=?,modified=?,page_count=1 WHERE id=?`, book.Size, book.Modified, book.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES('admin','admin','fixture','admin'),('reader','reader','fixture','reader'); INSERT INTO issue_identities(id,reference_json) VALUES('issue','{}')`); err != nil {
		t.Fatal(err)
	}
	admin, _, err := auth.NewSession(db, "admin", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	reader, _, err := auth.NewSession(db, "reader", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	a := New(db)
	t.Cleanup(func() {
		if err := a.cache.Close(); err != nil {
			t.Error(err)
		}
	})

	a.SetOCRProvider(apiFixtureOCR{})
	mux := http.NewServeMux()
	a.Register(mux)
	request := func(method, path, token, media string, body []byte, csrf bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		r.Header.Set("Origin", "https://hermes.test")
		r.Header.Set("Content-Type", media)
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "__Host-hermes", Value: token})
		}
		if csrf {
			r.Header.Set("X-Hermes-CSRF", auth.SessionCSRF(token))
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	path := "/api/books/" + book.ID + "/analysis"
	for _, tc := range []struct {
		token string
		csrf  bool
		code  int
	}{{"", false, 401}, {reader, true, 403}, {admin, false, 403}} {
		if w := request("POST", path, tc.token, "", nil, tc.csrf); w.Code != tc.code {
			t.Fatal("analysis authorization", w.Code, tc.code)
		}
	}
	if w := request("POST", path, admin, "", nil, true); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	a.runOmnibusSlice(context.Background())
	job, err := database.GetOmnibusAnalysis(context.Background(), db, book.ID)
	if err != nil || job.Status != "complete" {
		t.Fatal("native processing", job.Status, err)
	}
	var checkpoint analysisCheckpoint
	if err = json.Unmarshal(job.Checkpoint, &checkpoint); err != nil || !checkpoint.Complete || len(checkpoint.Features) != 0 {
		t.Fatal("unbounded completed checkpoint", err)
	}
	if checkpoint.OCR == nil || checkpoint.OCR.Status != "complete" || !bytes.Contains(job.Proposals, []byte(`"ocr_text"`)) {
		t.Fatal("ocr evidence did not reach review proposals", checkpoint.OCR, string(job.Proposals))
	}

	original, err := os.ReadFile(book.Path)
	if err != nil || sha256.Sum256(original) != sha256.Sum256(archive.Bytes()) {
		t.Fatal("source archive changed")
	}
	p := 1
	if err = database.SaveIssueSegment(context.Background(), db, "issue", database.IssueEdition{BookID: book.ID, Segment: 1, CoverPage: &p, IdentityEvidence: "manual", Size: book.Size, Modified: book.Modified}); err != nil {
		t.Fatal(err)
	}
	if w := request("GET", "/api/issues/issue/cover", reader, "", nil, false); w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatal("private extracted cover", w.Code)
	}
	for _, tc := range []struct {
		media string
		body  []byte
		code  int
	}{{"image/svg+xml", []byte("<svg/>"), 415}, {"image/jpeg", picture.Bytes(), 400}, {"image/png", []byte("invalid"), 400}, {"image/png", make([]byte, (2<<20)+1), 413}, {"image/png", picture.Bytes(), 204}} {
		if w := request("PUT", "/api/issues/issue/artwork", admin, tc.media, tc.body, true); w.Code != tc.code {
			t.Fatal("artwork validation", w.Code, tc.code, w.Body.String())
		}
	}
	if w := request("DELETE", "/api/issues/issue/artwork", reader, "", nil, true); w.Code != 403 {
		t.Fatal("reader artwork removal", w.Code)
	}
	if w := request("DELETE", "/api/issues/issue/artwork", admin, "", nil, true); w.Code != 204 {
		t.Fatal("admin artwork removal", w.Code)
	}
	if _, err = db.Exec(`UPDATE libraries SET type='manga' WHERE id='default'`); err != nil {
		t.Fatal(err)
	}
	if w := request("POST", path, admin, "", nil, true); w.Code != 400 {
		t.Fatal("manga accepted", w.Code)
	}
}
