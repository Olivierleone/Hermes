package main

import (
	"encoding/json"
	"hermes/internal/archive"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"
	"time"
)

// main runs the original single-CBZ HTTP server with one-based page routes; streams images without extracting the entire archive.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: hermes <file.cbz>")
	}

	start := time.Now()

	book, err := archive.OpenCBZ(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer book.Close()

	log.Printf("Indexed %d pages in %s",
		book.PageCount(), time.Since(start))

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/book", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"pages": book.PageCount(),
			"name":  path.Base(os.Args[1]),
		})
	})

	mux.HandleFunc("GET /api/page/{index}", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		index, err := strconv.Atoi(r.PathValue("index"))
		if err != nil || index < 1 || index > book.PageCount() {
			http.Error(w, "Invalid page", http.StatusBadRequest)
			return
		}

		name, err := book.PageName(index - 1)
		if err != nil {
			http.Error(w, "Page not found", http.StatusNotFound)
			return
		}

		page, err := book.OpenPage(index - 1)
		if err != nil {
			http.Error(w, "Unable to open page", http.StatusInternalServerError)
			return
		}
		defer page.Close()

		contentType := mime.TypeByExtension(path.Ext(name))
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")

		size, err := io.Copy(w, page)
		if err != nil {
			log.Printf("Page %d failed: %v", index, err)
			return
		}

		log.Printf("Page %d | %d bytes | %s",
			index, size, time.Since(start))
	})

	server := &http.Server{
		Addr:              "127.0.0.1:8099",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Legacy development server: loopback only, without authentication")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
