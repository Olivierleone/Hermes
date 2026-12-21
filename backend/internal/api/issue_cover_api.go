package api

import (
	"fmt"
	"hermes/internal/activity"
	"hermes/internal/database"
	"hermes/internal/thumbnail"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// At most 64 x 512 KiB of disposable issue thumbnails per server. No growing
// disk cache; only a temporary encoder file. Every hit still authorizes its source.
type issueThumbnailCache struct {
	mu     sync.Mutex
	images map[string][]byte
	order  []string
}

func (c *issueThumbnailCache) get(key string) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.images[key]
}
func (c *issueThumbnailCache) put(key string, data []byte) {
	if len(data) > 512*1024 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.images == nil {
		c.images = map[string][]byte{}
	}
	if _, ok := c.images[key]; ok {
		return
	}
	if len(c.order) >= 64 {
		delete(c.images, c.order[0])
		c.order = c.order[1:]
	}
	c.images[key] = data
	c.order = append(c.order, key)
}

var issueCoverSlot = make(chan struct{}, 1)

func (a *API) issueCover(w http.ResponseWriter, r *http.Request) {
	editions, err := database.GetIssueEditions(r.Context(), a.db, r.PathValue("id"))
	if err != nil {
		journeyFailure(w, err)
		return
	}
	var selected *database.IssueEdition

	// Prefer a deliberate manual cover selection.
	for i := range editions {
		e := &editions[i]
		if e.Status != "stale" &&
			e.CoverPage != nil &&
			e.CoverEvidence == "manual" &&
			(r.URL.Query().Get("book") == "" ||
				r.URL.Query().Get("book") == e.BookID) {
			selected = e
			break
		}
	}

	// Otherwise retain the existing verified cover selection.
	if selected == nil {
		for i := range editions {
			e := &editions[i]
			if e.Status != "stale" &&
				e.Status != "conflict" &&
				e.CoverPage != nil &&
				(r.URL.Query().Get("book") == "" ||
					r.URL.Query().Get("book") == e.BookID) {
				selected = e
				break
			}
		}
	}
	if selected == nil {
		var uploaded []byte
		if a.db.QueryRowContext(r.Context(), `SELECT image FROM issue_cover_overrides WHERE issue_id=?`, r.PathValue("id")).Scan(&uploaded) == nil {
			w.Header().Set("Content-Type", "image/jpeg")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Write(uploaded)
			return
		}
		writeError(w, 404, "Individual issue cover is unverified")
		return
	}
	a.serveIssueCover(w, r, *selected)
}

func (a *API) chronologyIssueCover(w http.ResponseWriter, r *http.Request) {
	location, err := database.GetChronologyIssueLocation(r.Context(), a.db, r.PathValue("id"))
	if err != nil {
		journeyFailure(w, err)
		return
	}
	if location.Status != "located" || location.CoverPage == nil {
		writeError(w, 404, "Individual issue cover is unverified")
		return
	}
	a.serveIssueCover(w, r, database.IssueEdition{BookID: location.BookID, CoverPage: location.CoverPage, Modified: location.SourceModified, Size: location.SourceSize})
}

func (a *API) serveIssueCover(w http.ResponseWriter, r *http.Request, selected database.IssueEdition) {
	book, ok := a.findBook(w, r, selected.BookID)
	if !ok {
		return
	}
	if book.Modified != selected.Modified || book.Size != selected.Size {
		writeError(w, 409, "Issue source changed")
		return
	}
	source, ok := a.authorizeReaderArchive(w, book)
	if !ok {
		return
	}
	key := fmt.Sprintf("%s:%d:%d:%d:v1", book.ID, book.Modified, book.Size, *selected.CoverPage)
	data := a.issueThumbnails.get(key)
	if data == nil {
		if activity.Reader.Busy() {
			w.Header().Set("Retry-After", "2")
			writeError(w, 503, "Reader has priority")
			return
		}
		select {
		case issueCoverSlot <- struct{}{}:
			defer func() { <-issueCoverSlot }()
		default:
			w.Header().Set("Retry-After", "2")
			writeError(w, 503, "Thumbnail generation busy")
			return
		}
		if r.Context().Err() != nil {
			return
		}
		if !activity.Background.TryBeginCover() {
			w.Header().Set("Retry-After", "2")
			writeError(w, 503, "Background processing busy")
			return
		}
		defer activity.Background.EndCover()
		reader, release, err := a.cache.AcquireAuthorized(book.ID, source, book.Size, book.Modified)
		if err != nil {
			writeError(w, 503, "Archive unavailable")
			return
		}
		defer release()
		if *selected.CoverPage > reader.PageCount() {
			writeError(w, 409, "Cover location changed")
			return
		}
		page, err := reader.OpenPage(*selected.CoverPage - 1)
		if err != nil {
			writeError(w, 422, "Unable to extract cover")
			return
		}
		defer page.Close()
		dir, err := os.MkdirTemp("", "hermes-issue-cover-")
		if err != nil {
			writeError(w, 503, "Thumbnail storage unavailable")
			return
		}
		destination := filepath.Join(dir, "cover.jpg")
		defer os.Remove(dir)
		defer os.Remove(destination)
		if err = thumbnail.Generate(page, destination); err != nil {
			writeError(w, 422, "Invalid issue cover")
			return
		}
		info, err := os.Stat(destination)
		if err != nil || info.Size() > 512*1024 {
			writeError(w, 413, "Issue thumbnail exceeds limit")
			return
		}
		data, err = os.ReadFile(destination)
		if err != nil {
			writeError(w, 503, "Thumbnail unavailable")
			return
		}
		a.issueThumbnails.put(key, data)
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(data)
}
