// Package api exposes the HTTP library and reading endpoints.
package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"hermes/internal/offline"
	"io"
	"log"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"hermes/internal/activity"
	"hermes/internal/archive"
	"hermes/internal/cache"
	"hermes/internal/coverqueue"
	"hermes/internal/database"
)

// readerPageSlots bounds simultaneous page decompression
// requests without interfering with cached cover delivery.
var readerPageSlots = make(chan struct{}, 8)

// API owns the library database reference and shared archive cache used by HTTP handlers.
type API struct {
	synopsisProvider *offline.SynopsisProvider
	offlineProvider  *offline.Provider
	db               *sql.DB
	cache            *cache.ArchiveCache
	coverDispatcher  *coverqueue.Dispatcher
}

// New constructs an API for db with a cache of up to 16 indexed archives. The caller owns db.
func New(db *sql.DB) *API {
	return &API{
		db:    db,
		cache: cache.NewArchiveCache(16),
	}
}

// Register registers method-specific health, library, cover, page and reading progress routes on mux.
func (a *API) Register(mux *http.ServeMux) {
	a.registerTimelineRoutes(mux)
	a.registerUniverseRoutes(mux)
	mux.HandleFunc("GET /api/libraries", a.listLibraries)
	mux.HandleFunc("GET /api/libraries/{id}", a.getLibrary)
	mux.HandleFunc("POST /api/libraries", a.createLibrary)
	mux.HandleFunc("PUT /api/libraries/{id}", a.configureLibrary)
	mux.HandleFunc("POST /api/libraries/{id}/scan", a.scanLibrary)
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/covers/status", a.getCoverGenerationStatus)
	mux.HandleFunc("POST /api/covers/pause", a.pauseCoverGeneration)
	mux.HandleFunc("POST /api/covers/resume", a.resumeCoverGeneration)
	mux.HandleFunc("POST /api/covers/retry", a.retryCoverGeneration)
	mux.HandleFunc("GET /api/series", a.listSeries)
	mux.HandleFunc("GET /api/series/{id}", a.getSeries)
	mux.HandleFunc("GET /api/series/{id}/identity", a.getSeriesIdentity)
	mux.HandleFunc("GET /api/series/{id}/identity-candidates", a.getSeriesIdentityCandidates)
	mux.HandleFunc("PUT /api/series/{id}/identity", a.setSeriesIdentity)
	mux.HandleFunc("DELETE /api/series/{id}/identity", a.resetSeriesIdentity)
	mux.HandleFunc("GET /api/books", a.listBooks)
	mux.HandleFunc("GET /api/continue-reading", a.continueReading)
	mux.HandleFunc("GET /api/recently-added", a.recentlyAdded)
	mux.HandleFunc("GET /api/books/{id}", a.getBook)
	mux.HandleFunc("GET /api/books/{id}/metadata", a.getMetadata)
	mux.HandleFunc("PUT /api/books/{id}/metadata", a.saveMetadata)
	mux.HandleFunc("DELETE /api/books/{id}/metadata", a.resetMetadata)
	mux.HandleFunc("GET /api/books/{id}/cover", a.cover)
	mux.HandleFunc("GET /api/books/{id}/artwork", a.getArtwork)
	mux.HandleFunc("GET /api/books/{id}/artwork/preview", a.previewArtwork)
	mux.HandleFunc("PUT /api/books/{id}/artwork", a.saveArtwork)
	mux.HandleFunc("POST /api/books/{id}/artwork/upload", a.uploadArtwork)
	mux.HandleFunc("DELETE /api/books/{id}/artwork", a.resetArtwork)
	mux.HandleFunc("POST /api/books/{id}/cover/status", a.serveCoverStatus)
	mux.HandleFunc("GET /api/books/{id}/page/{index}", a.page)
	mux.HandleFunc("POST /api/books/{id}/prepare", a.prepareArchive)
	mux.HandleFunc("GET /api/books/{id}/progress", a.getProgress)
	mux.HandleFunc("PUT /api/books/{id}/progress", a.saveProgress)
	mux.HandleFunc("POST /api/books/{id}/complete", a.completeBook)
	mux.HandleFunc("DELETE /api/books/{id}/progress", a.resetProgress)
}

// writeJSON writes a JSON response with the supplied status and nosniff header. Encoding errors are not returned.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a JSON error object containing the supplied public message and HTTP status.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

// health checks database connectivity and reports application version and cached archive count; returns 503 on database failure.
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if err := a.db.PingContext(r.Context()); err != nil {
		writeError(w, 503, "Database unavailable")
		return
	}

	writeJSON(w, 200, map[string]any{
		"status":       "ok",
		"version":      "0.5.0",
		"openArchives": a.cache.Count(),
	})
}

// listBooks handles paginated available-book queries with search, format and reading-status filters. Invalid numeric query values fall back to database defaults.
func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	limit, _ := strconv.Atoi(query.Get("limit"))
	offset, _ := strconv.Atoi(query.Get("offset"))

	result, err := database.ListBooks(
		a.db,
		query.Get("search"),
		query.Get("format"),
		limit,
		offset,
		query.Get("status"),
		query.Get("libraryId"),
	)

	if err != nil {
		log.Printf("List books: %v", err)
		writeError(w, 500, "Unable to retrieve library")
		return
	}

	writeJSON(w, 200, result)
}

// findBook looks up an available book by id. Returns false after writing a 404 or 500 response on failure.
func (a *API) findBook(w http.ResponseWriter, id string) (database.BookRecord, bool) {
	book, err := database.GetBook(a.db, id)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Book not found")
		return book, false
	}

	if err != nil {
		log.Printf("Get book: %v", err)
		writeError(w, 500, "Unable to retrieve book")
		return book, false
	}

	return book, true
}

// getBook returns book metadata, lazily indexing supported archives when their page count is unknown. Releases the cache reference after use.
func (a *API) getBook(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r.PathValue("id"))
	if !ok {
		return
	}

	authorizedPath := ""

	if archive.IsSupported(book.Format) {
		var authorized bool

		authorizedPath, authorized =
			a.authorizeReaderArchive(w, book)

		if !authorized {
			return
		}
	}

	if archive.IsSupported(book.Format) && book.PageCount == 0 {
		finish := activity.Reader.Begin()
		defer finish()
		reader, release, err := a.cache.Acquire(
			book.ID, authorizedPath, book.Size, book.Modified,
		)

		if err != nil {
			log.Printf("Open archive: %v", err)
			writeError(w, 503, "Unable to open archive")
			return
		}

		defer release()

		book.PageCount = reader.PageCount()

		if err := database.UpdatePageCount(
			a.db, book.ID, book.PageCount,
		); err != nil {
			log.Printf("Update page count: %v", err)
		}
	}

	writeJSON(w, 200, book)
}

// cover delegates the cover endpoint to the thumbnail handler.
func (a *API) cover(w http.ResponseWriter, r *http.Request) {
	a.serveThumbnail(w, r)
}

// page validates a positive one-based URL page index before delegating to servePage.
func (a *API) page(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.PathValue("index"))

	if err != nil || index < 1 {
		writeError(w, 400, "Invalid page number")
		return
	}

	a.servePage(w, r, index)
}

// servePage streams a one-based page from a cached archive, translating to a zero-based archive index. Closes the page stream and releases the archive reference. Rejects unsupported formats and invalid pages.
func (a *API) servePage(
	w http.ResponseWriter,
	r *http.Request,
	index int,
) {
	select {
	case readerPageSlots <- struct{}{}:
		defer func() { <-readerPageSlots }()
	case <-r.Context().Done():
		return
	}

	if r.Context().Err() != nil {
		return
	}
	finish := activity.Reader.Begin()
	defer finish()

	start := time.Now()

	book, ok := a.findBook(w, r.PathValue("id"))
	if !ok {
		return
	}

	if !archive.IsSupported(book.Format) {
		writeError(w, 501, "Reading format not implemented yet")
		return
	}

	authorizedPath, authorized :=
		a.authorizeReaderArchive(w, book)

	if !authorized {
		return
	}

	reader, release, err := a.cache.Acquire(
		book.ID, authorizedPath, book.Size, book.Modified,
	)

	if err != nil {
		log.Printf("Archive cache: %v", err)
		writeError(w, 503, "Unable to open archive")
		return
	}

	defer release()

	if index > reader.PageCount() {
		writeError(w, 404, "Page not found")
		return
	}

	name, err := reader.PageName(index - 1)
	if err != nil {
		writeError(w, 404, "Page not found")
		return
	}

	page, err := reader.OpenPage(index - 1)

	if errors.Is(err, archive.ErrPageSizeLimit) {
		w.Header().Set("Cache-Control", "no-store")
		writeError(w, 413, "Comic page exceeds supported size")
		return
	}

	if err != nil {
		writeError(w, 500, "Unable to open page")
		return
	}

	defer page.Close()

	contentType := mime.TypeByExtension(
		strings.ToLower(path.Ext(name)),
	)

	if !strings.HasPrefix(contentType, "image/") {
		contentType = "application/octet-stream"
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	size, err := io.Copy(w, page)

	if err != nil {
		log.Printf("Page streaming interrupted: %v", err)
		return
	}

	log.Printf("Book %.8s | Page %d | %d bytes | %s",
		book.ID, index, size, time.Since(start))
}

// SetCoverDispatcher attaches the background cover scheduler.
// Must be called before the HTTP server starts accepting requests.
func (a *API) SetCoverDispatcher(
	dispatcher *coverqueue.Dispatcher,
) {
	a.coverDispatcher = dispatcher
}

// RequestInitialCoverScheduling schedules configured libraries
// for cache reconciliation when the server starts.
//
// Unconfigured or unauthorized library roots are excluded.
// Existing cached covers are preserved by the scheduler.
func (a *API) RequestInitialCoverScheduling() error {
	if a.coverDispatcher == nil {
		return nil
	}

	libraries, err := database.ListLibraries(a.db)
	if err != nil {
		return err
	}

	for _, library := range libraries {
		if strings.TrimSpace(library.RootPath) == "" {
			continue
		}

		if _, err := validateAllowedRoot(library.RootPath); err != nil {
			log.Printf(
				"Startup cover scheduling skipped library %s: %v",
				library.ID, err,
			)
			continue
		}

		a.coverDispatcher.Request(library.ID)
	}

	return nil
}
