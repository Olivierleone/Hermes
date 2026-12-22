package api

import (
	"archive/zip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/auth"
	"hermes/internal/database"
)

func TestShowcaseLiveOCR(t *testing.T) {
	images := os.Getenv("HERMES_SHOWCASE_TEST_IMAGES")

	if images == "" {
		t.Skip("external showcase test images not configured")
	}

	_, db, book := newCoverStatusTestServer(t)

	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")

	file, err := os.Create(book.Path)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	names := []string{
		"hermes-interior-test.jpg",
		"hermes-previous-test.jpg",
		"hermes-back-test.jpg",
	}

	pages := []string{
		"001.jpg",
		"002.jpg",
		"003.jpg",
	}

	for i, name := range names {
		data, err := os.ReadFile(filepath.Join(images, name))
		if err != nil {
			t.Fatal(err)
		}

		entry, err := writer.Create(pages[i])
		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(book.Path)
	if err != nil {
		t.Fatal(err)
	}

	book.Size = info.Size()
	book.Modified = info.ModTime().UnixNano()

	if _, err := db.Exec(`
UPDATE books SET size=?, modified=?, page_count=3
WHERE id=?
`, book.Size, book.Modified, book.ID); err != nil {
		t.Fatal(err)
	}

	hash, err := auth.HashPassword("synthetic-password")
	if err != nil {
		t.Fatal(err)
	}

	if err := database.CreateFirstAdministrator(
		db, "owner", "owner", hash,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
INSERT INTO users(id,username,password_hash,role)
VALUES('reader','reader',?,'reader')
`, hash); err != nil {
		t.Fatal(err)
	}

	token, _, err := auth.NewSession(
		db, "reader", time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}

	handler := New(db)

	if handler.ocr == nil {
		t.Fatal("real OCR provider unavailable")
	}

	t.Cleanup(func() {
		if err := handler.cache.Close(); err != nil {
			t.Error(err)
		}
	})

	mux := http.NewServeMux()
	handler.Register(mux)

	request := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Origin", "https://hermes.test")
		r.Header.Set("X-Hermes-Account", "reader")

		r.AddCookie(&http.Cookie{
			Name:  "__Host-hermes",
			Value: token,
		})

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	base := "/api/books/" + book.ID

	scan := func(label string) {
		started := time.Now()

		response := request(
			base + "/showcase/candidates?visual=1",
		)

		t.Logf("%s: %s", label, time.Since(started))
		t.Logf("HTTP %d: %s", response.Code, response.Body)

		if response.Code != 200 {
			t.Fatal("candidate request failed")
		}

		var result showcaseCandidatesResponse

		if err := json.Unmarshal(
			response.Body.Bytes(), &result,
		); err != nil {
			t.Fatal(err)
		}

		for _, candidate := range result.Candidates {
			if candidate.Surface == "back" &&
				candidate.SourcePage == 3 &&
				candidate.Evidence == "ocr_collection" {
				return
			}
		}

		t.Fatal("real back cover was not detected")
	}

	scan("FIRST DETECTION")

	key := showcaseDetectionKey{
		BookID:   book.ID,
		Modified: book.Modified,
		Size:     book.Size,
	}

	if _, ok := showcaseVisualCache.get(key); !ok {
		t.Fatal("successful detection was not cached")
	}

	t.Log("CACHE ENTRY VERIFIED")

	handler.SetOCRProvider(nil)

	scan("CACHED DETECTION WITH OCR DISABLED")

	preview := request(
		base + "/artwork/preview?page=3&source=archive",
	)

	if preview.Code != 200 {
		t.Fatalf(
			"reader artwork access failed: HTTP %d",
			preview.Code,
		)
	}

	if preview.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatal("unexpected artwork content type")
	}

	t.Logf(
		"READER ARTWORK ACCESS VERIFIED: %d bytes",
		preview.Body.Len(),
	)
}
