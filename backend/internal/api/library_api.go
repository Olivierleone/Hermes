package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"hermes/internal/archive"
	"hermes/internal/cache"
	"hermes/internal/database"
)

type API struct {
	db    *sql.DB
	cache *cache.ArchiveCache
}

func New(db *sql.DB) *API {
	return &API{
		db:    db,
		cache: cache.NewArchiveCache(16),
	}
}

func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/books", a.listBooks)
	mux.HandleFunc("GET /api/books/{id}", a.getBook)
	mux.HandleFunc("GET /api/books/{id}/cover", a.cover)
	mux.HandleFunc("GET /api/books/{id}/page/{index}", a.page)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if err := a.db.PingContext(r.Context()); err != nil {
		writeError(w, 503, "Database unavailable")
		return
	}

	writeJSON(w, 200, map[string]any{
		"status":       "ok",
		"version":      "0.2.0",
		"openArchives": a.cache.Count(),
	})
}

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
	)

	if err != nil {
		log.Printf("List books: %v", err)
		writeError(w, 500, "Unable to retrieve library")
		return
	}

	writeJSON(w, 200, result)
}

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

func (a *API) getBook(w http.ResponseWriter, r *http.Request) {
	book, ok := a.findBook(w, r.PathValue("id"))
	if !ok {
		return
	}

	if archive.IsSupported(book.Format) && book.PageCount == 0 {
		reader, release, err := a.cache.Acquire(
			book.ID, book.Path, book.Size, book.Modified,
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

func (a *API) cover(w http.ResponseWriter, r *http.Request) {
	a.serveThumbnail(w, r)
}

func (a *API) page(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.PathValue("index"))

	if err != nil || index < 1 {
		writeError(w, 400, "Invalid page number")
		return
	}

	a.servePage(w, r, index)
}

func (a *API) servePage(
	w http.ResponseWriter,
	r *http.Request,
	index int,
) {
	start := time.Now()

	book, ok := a.findBook(w, r.PathValue("id"))
	if !ok {
		return
	}

	if !archive.IsSupported(book.Format) {
		writeError(w, 501, "Reading format not implemented yet")
		return
	}

	reader, release, err := a.cache.Acquire(
		book.ID, book.Path, book.Size, book.Modified,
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

