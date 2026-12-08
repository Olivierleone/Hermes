package api

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"hermes/internal/thumbnail"
)

var coverLocks [64]sync.Mutex

func (a *API) serveThumbnail(
	w http.ResponseWriter,
	r *http.Request,
) {
	start := time.Now()

	book, ok := a.findBook(w, r.PathValue("id"))
	if !ok {
		return
	}

	if book.Format != "cbz" {
		writeError(w, 501, "Cover format not supported yet")
		return
	}

	cacheDir := os.Getenv("HERMES_CACHE_DIR")

	if cacheDir == "" {
		cacheDir = filepath.Join(os.TempDir(), "hermes-data", "cache")
	}

	filename := fmt.Sprintf(
		"%s-%d-%d-v1-600.jpg",
		book.ID,
		book.Modified,
		book.Size,
	)

	destination := filepath.Join(cacheDir, "covers", filename)

	lock := &coverLocks[int(book.ID[0])%len(coverLocks)]
	lock.Lock()

	status := "HIT"

	if _, err := os.Stat(destination); err != nil {
		status = "MISS"

		err := a.generateThumbnail(
			book.ID,
			book.Path,
			book.Size,
			book.Modified,
			destination,
		)

		if err != nil {
			lock.Unlock()
			log.Printf("Thumbnail generation failed: %v", err)

			a.servePage(w, r, 1)
			return
		}
	}

	lock.Unlock()

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Hermes-Cache", status)

	http.ServeFile(w, r, destination)

	log.Printf("Cover %.8s | %s | %s",
		book.ID, status, time.Since(start))
}

func (a *API) generateThumbnail(
	id string,
	path string,
	size int64,
	modified int64,
	destination string,
) error {
	book, release, err := a.cache.Acquire(
		id, path, size, modified,
	)

	if err != nil {
		return err
	}

	defer release()

	page, err := book.OpenPage(0)
	if err != nil {
		return err
	}

	defer page.Close()

	return thumbnail.Generate(page, destination)
}
