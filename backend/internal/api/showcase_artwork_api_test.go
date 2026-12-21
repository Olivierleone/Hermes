package api

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"hermes/internal/auth"
	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

func TestShowcaseArtworkWorkflow(t *testing.T) {
	_, db, book := newCoverStatusTestServer(t)

	t.Setenv("HERMES_ARTWORK_DIR", t.TempDir())
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")

	makeImage := func(w, h int, c color.NRGBA) []byte {
		t.Helper()

		img := image.NewNRGBA(image.Rect(0, 0, w, h))

		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				img.SetNRGBA(x, y, c)
			}
		}

		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}

		return buf.Bytes()
	}

	front := makeImage(200, 300, color.NRGBA{R: 220, A: 255})
	spine := makeImage(40, 300, color.NRGBA{G: 220, A: 255})
	back := makeImage(200, 300, color.NRGBA{B: 220, A: 255})

	file, err := os.Create(book.Path)
	if err != nil {
		t.Fatal(err)
	}

	writer := zip.NewWriter(file)

	for i, data := range [][]byte{front, spine, back} {
		names := []string{"001_front_cover.png", "002_spine.png", "003_back_cover.png"}

		entry, err := writer.Create(names[i])
		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}

	metadataEntry, err := writer.Create("ComicInfo.xml")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := metadataEntry.Write([]byte(
		`<ComicInfo><Pages>` +
			`<Page Image="0" Type="FrontCover"/>` +
			`<Page Image="2" Type="BackCover"/>` +
			`</Pages></ComicInfo>`,
	)); err != nil {
		t.Fatal(err)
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

	original, err := os.ReadFile(book.Path)
	if err != nil {
		t.Fatal(err)
	}

	archiveHash := sha256.Sum256(original)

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

	readerToken, _, err := auth.NewSession(
		db, "reader", time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	handler := New(db)
	handler.Register(mux)

	t.Cleanup(func() {
		if err := handler.cache.Close(); err != nil {
			t.Error(err)
		}
	})

	loginBody, _ := json.Marshal(map[string]string{
		"username": "owner",
		"password": "synthetic-password",
	})

	login := httptest.NewRequest(
		"POST", "/api/auth/login",
		bytes.NewReader(loginBody),
	)
	login.Header.Set("Origin", "https://hermes.test")
	login.Header.Set("Content-Type", "application/json")

	logged := httptest.NewRecorder()
	mux.ServeHTTP(logged, login)

	if logged.Code != 200 {
		t.Fatalf("login: %d %s", logged.Code, logged.Body)
	}

	cookies := logged.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("missing administrator session")
	}

	var session struct {
		CSRF string `json:"csrf"`
	}

	if err := json.Unmarshal(
		logged.Body.Bytes(), &session,
	); err != nil || session.CSRF == "" {
		t.Fatal("missing CSRF token")
	}

	base := "/api/books/" + book.ID + "/showcase"

	fingerprint := "?sourceModified=" +
		strconv.FormatInt(book.Modified, 10) +
		"&sourceSize=" + strconv.FormatInt(book.Size, 10)

	request := func(
		method, path string,
		data []byte,
		reader bool,
		contentType string,
	) *httptest.ResponseRecorder {
		r := httptest.NewRequest(
			method, path, bytes.NewReader(data),
		)

		r.Header.Set("Origin", "https://hermes.test")
		r.Header.Set("Content-Type", contentType)

		if reader {
			r.AddCookie(&http.Cookie{
				Name:  "__Host-hermes",
				Value: readerToken,
			})
			r.Header.Set("X-Hermes-Account", "reader")
		} else {
			r.AddCookie(cookies[0])
			r.Header.Set("X-Hermes-Account", "owner")
			r.Header.Set("X-Hermes-CSRF", session.CSRF)
		}

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	expect := func(w *httptest.ResponseRecorder, code int) {
		t.Helper()
		if w.Code != code {
			t.Fatalf(
				"expected %d, got %d: %s",
				code, w.Code, w.Body,
			)
		}
	}

	assign := func(surface string, page int, crop thumbnail.CropRectangle) *httptest.ResponseRecorder {
		data, err := json.Marshal(showcaseArtworkInput{
			SourceModified: strconv.FormatInt(book.Modified, 10),
			SourceSize:     &book.Size,
			SourcePage:     page,
			Crop:           crop,
		})

		if err != nil {
			t.Fatal(err)
		}

		return request(
			"PUT", base+"/"+surface,
			data, false, "application/json",
		)
	}

	full := thumbnail.CropRectangle{
		Width:  1,
		Height: 1,
	}

	list := func(expected int) []database.ShowcaseArtwork {
		t.Helper()

		w := request("GET", base, nil, true, "")
		expect(w, 200)

		var items []database.ShowcaseArtwork

		if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
			t.Fatal(err)
		}

		if len(items) != expected {
			t.Fatalf("expected %d surfaces, got %d", expected, len(items))
		}

		return items
	}

	checkImage := func(surface string, width, height int, channel string) {
		t.Helper()

		w := request(
			"GET", base+"/"+surface+"/image",
			nil, true, "",
		)
		expect(w, 200)

		if w.Header().Get("Content-Type") != "image/jpeg" {
			t.Fatal("incorrect surface image content type")
		}

		img, err := jpeg.Decode(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}

		if img.Bounds().Dx() != width || img.Bounds().Dy() != height {
			t.Fatalf("incorrect %s dimensions: %v", surface, img.Bounds())
		}

		r, g, b, _ := img.At(width/2, height/2).RGBA()

		switch channel {
		case "red":
			if r <= g || r <= b {
				t.Fatal("incorrect red artwork")
			}
		case "green":
			if g <= r || g <= b {
				t.Fatal("incorrect green artwork")
			}
		case "blue":
			if b <= r || b <= g {
				t.Fatal("incorrect blue artwork")
			}
		}
	}

	coverPath := thumbnail.CoverPath(
		book.ID, book.Modified, book.Size,
	)

	if err := os.MkdirAll(filepath.Dir(coverPath), 0700); err != nil {
		t.Fatal(err)
	}

	originalCover := []byte("untouched library cover")

	if err := os.WriteFile(coverPath, originalCover, 0600); err != nil {
		t.Fatal(err)
	}

	t.Run("initial empty assignments", func(t *testing.T) {
		list(0)

		expect(request(
			"GET", base+"/spine/image",
			nil, true, "",
		), 404)
	})

	t.Run("candidate endpoint requires authentication", func(t *testing.T) {
		r := httptest.NewRequest("GET", base+"/candidates", nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		expect(w, 401)
	})

	t.Run("detect authentic artwork candidates", func(t *testing.T) {
		w := request(
			"GET", base+"/candidates",
			nil, true, "",
		)

		expect(w, 200)

		var response showcaseCandidatesResponse

		if err := json.Unmarshal(
			w.Body.Bytes(), &response,
		); err != nil {
			t.Fatal(err)
		}

		if response.SourceModified != strconv.FormatInt(book.Modified, 10) ||
			response.SourceSize != book.Size {
			t.Fatal("incorrect source fingerprint")
		}

		if response.PageCount != 3 {
			t.Fatal("incorrect candidate page count")
		}

		if response.ComicInfoStatus != "verified" {
			t.Fatalf(
				"metadata verification failed: %s",
				response.ComicInfoStatus,
			)
		}

		if len(response.Candidates) != 3 {
			t.Fatalf(
				"unexpected candidates: %+v",
				response.Candidates,
			)
		}

		expectedPages := map[string]int{
			"front": 1,
			"spine": 2,
			"back":  3,
		}

		expectedEvidence := map[string]string{
			"front": "corroborated",
			"spine": "filename",
			"back":  "corroborated",
		}

		seen := make(map[string]bool)

		for _, candidate := range response.Candidates {
			if seen[candidate.Surface] ||
				candidate.SourcePage != expectedPages[candidate.Surface] ||
				candidate.Evidence != expectedEvidence[candidate.Surface] ||
				!candidate.ReviewRequired {
				t.Fatalf("incorrect candidate: %+v", candidate)
			}

			seen[candidate.Surface] = true
		}
	})

	t.Run("candidate discovery does not save assignments", func(t *testing.T) {
		expect(request(
			"GET", base+"/candidates",
			nil, false, "",
		), 200)

		list(0)
	})

	t.Run("missing candidate book rejected", func(t *testing.T) {
		expect(request(
			"GET", "/api/books/missing/showcase/candidates",
			nil, true, "",
		), 404)
	})

	t.Run("assign all archive surfaces", func(t *testing.T) {
		expect(assign("front", 1, full), 200)
		expect(assign("spine", 2, full), 200)
		expect(assign("back", 3, full), 200)
		list(3)
	})

	t.Run("reader retrieves authentic textures", func(t *testing.T) {
		checkImage("front", 200, 300, "red")
		checkImage("spine", 40, 300, "green")
		checkImage("back", 200, 300, "blue")
	})

	t.Run("missing fingerprint rejected", func(t *testing.T) {
		data, err := json.Marshal(map[string]any{
			"sourcePage": 1,
			"crop":       full,
		})

		if err != nil {
			t.Fatal(err)
		}

		expect(request(
			"PUT", base+"/front",
			data, false, "application/json",
		), 400)

		expect(request(
			"POST", base+"/spine/upload",
			spine, false, "application/octet-stream",
		), 400)

		expect(request(
			"DELETE", base+"/back",
			nil, false, "",
		), 400)

		list(3)
	})

	t.Run("stale fingerprint rejected", func(t *testing.T) {
		staleModified := strconv.FormatInt(book.Modified-1, 10)

		data, err := json.Marshal(showcaseArtworkInput{
			SourceModified: staleModified,
			SourceSize:     &book.Size,
			SourcePage:     3,
			Crop:           full,
		})

		if err != nil {
			t.Fatal(err)
		}

		staleQuery := "?sourceModified=" + staleModified +
			"&sourceSize=" + strconv.FormatInt(book.Size, 10)

		expect(request(
			"PUT", base+"/front",
			data, false, "application/json",
		), 409)

		expect(request(
			"POST", base+"/spine/upload"+staleQuery,
			front, false, "application/octet-stream",
		), 409)

		expect(request(
			"DELETE", base+"/back"+staleQuery,
			nil, false, "",
		), 409)

		list(3)
		checkImage("front", 200, 300, "red")
		checkImage("spine", 40, 300, "green")
		checkImage("back", 200, 300, "blue")
	})

	t.Run("archive crop preserved", func(t *testing.T) {
		expect(assign("spine", 1, thumbnail.CropRectangle{
			X:      0.25,
			Width:  0.2,
			Height: 1,
		}), 200)

		checkImage("spine", 40, 300, "red")
		list(3)
	})

	t.Run("out of range page rejected", func(t *testing.T) {
		expect(assign("spine", 999, full), 422)
		checkImage("spine", 40, 300, "red")
	})

	t.Run("upload independent surface", func(t *testing.T) {
		expect(request(
			"POST", base+"/spine/upload"+fingerprint,
			spine, false, "application/octet-stream",
		), 200)

		checkImage("spine", 40, 300, "green")

		items := list(3)
		if items[1].Source != "upload" {
			t.Fatal("upload source not persisted")
		}
	})

	t.Run("recrop uploaded original", func(t *testing.T) {
		before := list(3)
		originalKey := before[1].OriginalKey

		data, err := json.Marshal(showcaseArtworkInput{
			Source:         "upload",
			SourceModified: strconv.FormatInt(book.Modified, 10),
			SourceSize:     &book.Size,
			SourcePage:     1,
			Crop: thumbnail.CropRectangle{
				Width:  0.5,
				Height: 1,
			},
		})

		if err != nil {
			t.Fatal(err)
		}

		expect(request(
			"PUT", base+"/spine",
			data, false, "application/json",
		), 200)

		checkImage("spine", 20, 300, "green")

		after := list(3)

		if after[1].Source != "upload" ||
			after[1].Revision <= before[1].Revision {
			t.Fatal("uploaded crop revision not persisted")
		}

		if after[1].OriginalKey != originalKey {
			t.Fatal("original upload reference changed")
		}
	})

	t.Run("preview preserves original uploaded bytes", func(t *testing.T) {
		w := request(
			"GET", base+"/spine/preview"+fingerprint,
			nil, false, "",
		)

		expect(w, 200)

		if !bytes.Equal(w.Body.Bytes(), spine) {
			t.Fatal("original uploaded image changed")
		}

		if w.Header().Get("Content-Type") != "image/png" ||
			w.Header().Get("X-Artwork-Width") != "40" ||
			w.Header().Get("X-Artwork-Height") != "300" {
			t.Fatal("incorrect original preview metadata")
		}

		checkImage("spine", 20, 300, "green")
	})

	t.Run("original preview requires administrator", func(t *testing.T) {
		expect(request(
			"GET", base+"/spine/preview"+fingerprint,
			nil, true, "",
		), 403)

		r := httptest.NewRequest(
			"GET", base+"/spine/preview"+fingerprint,
			nil,
		)

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		expect(w, 401)
	})

	t.Run("preview rejects missing upload", func(t *testing.T) {
		expect(request(
			"GET", base+"/front/preview"+fingerprint,
			nil, false, "",
		), 404)
	})

	t.Run("preview rejects stale fingerprint", func(t *testing.T) {
		stale := "?sourceModified=" +
			strconv.FormatInt(book.Modified-1, 10) +
			"&sourceSize=" + strconv.FormatInt(book.Size, 10)

		expect(request(
			"GET", base+"/spine/preview"+stale,
			nil, false, "",
		), 409)
	})

	t.Run("restore full uploaded original", func(t *testing.T) {
		data, err := json.Marshal(showcaseArtworkInput{
			Source:         "upload",
			SourceModified: strconv.FormatInt(book.Modified, 10),
			SourceSize:     &book.Size,
			SourcePage:     1,
			Crop:           full,
		})

		if err != nil {
			t.Fatal(err)
		}

		expect(request(
			"PUT", base+"/spine",
			data, false, "application/json",
		), 200)

		checkImage("spine", 40, 300, "green")
	})

	t.Run("missing uploaded source rejected", func(t *testing.T) {
		data, err := json.Marshal(showcaseArtworkInput{
			Source:         "upload",
			SourceModified: strconv.FormatInt(book.Modified, 10),
			SourceSize:     &book.Size,
			SourcePage:     1,
			Crop:           full,
		})

		if err != nil {
			t.Fatal(err)
		}

		expect(request(
			"PUT", base+"/front",
			data, false, "application/json",
		), 404)

		checkImage("front", 200, 300, "red")
	})

	t.Run("invalid source type rejected", func(t *testing.T) {
		data, err := json.Marshal(showcaseArtworkInput{
			Source:         "external",
			SourceModified: strconv.FormatInt(book.Modified, 10),
			SourceSize:     &book.Size,
			SourcePage:     1,
			Crop:           full,
		})

		if err != nil {
			t.Fatal(err)
		}

		expect(request(
			"PUT", base+"/spine",
			data, false, "application/json",
		), 400)

		checkImage("spine", 40, 300, "green")
	})

	t.Run("invalid upload preserves artwork", func(t *testing.T) {
		expect(request(
			"POST", base+"/spine/upload"+fingerprint,
			[]byte("invalid image"),
			false, "application/octet-stream",
		), 422)

		checkImage("spine", 40, 300, "green")
	})

	t.Run("reset individual surface", func(t *testing.T) {
		expect(request(
			"DELETE", base+"/spine"+fingerprint,
			nil, false, "",
		), 200)

		list(2)

		expect(request(
			"GET", base+"/spine/image",
			nil, true, "",
		), 404)

		checkImage("front", 200, 300, "red")
		checkImage("back", 200, 300, "blue")
	})

	t.Run("library cover and archive unchanged", func(t *testing.T) {
		current, err := os.ReadFile(book.Path)
		if err != nil {
			t.Fatal(err)
		}

		if sha256.Sum256(current) != archiveHash {
			t.Fatal("source archive was modified")
		}

		currentCover, err := os.ReadFile(coverPath)
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(currentCover, originalCover) {
			t.Fatal("library cover was modified")
		}
	})

	t.Run("changed archive texture rejected", func(t *testing.T) {
		file, err := os.OpenFile(book.Path, os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}

		_, err = file.Write([]byte("changed"))
		closeErr := file.Close()

		if err != nil || closeErr != nil {
			t.Fatal("unable to modify synthetic fixture")
		}

		expect(request(
			"GET", base+"/front/image",
			nil, true, "",
		), 409)

		expect(request(
			"GET", base+"/candidates",
			nil, true, "",
		), 409)
	})
}
