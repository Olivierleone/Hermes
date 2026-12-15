//go:build hermes_web

package main

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed webdist
var embeddedFrontend embed.FS

func withWebFrontend(api http.Handler) http.Handler {
	root, err := fs.Sub(embeddedFrontend, "webdist")
	if err != nil {
		panic(err)
	}

	index, err := fs.ReadFile(root, "index.html")
	if err != nil {
		panic(err)
	}

	files := http.FileServer(http.FS(root))

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		clean := path.Clean(r.URL.Path)

		// All API requests retain existing authentication.
		if clean == "/api" ||
			strings.HasPrefix(clean, "/api/") ||
			strings.HasPrefix(r.URL.Path, "/api/") {
			api.ServeHTTP(w, r)
			return
		}

		if r.Method != "GET" && r.Method != "HEAD" {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", 405)
			return
		}

		w.Header().Set(
			"X-Content-Type-Options", "nosniff",
		)
		w.Header().Set(
			"Referrer-Policy", "no-referrer",
		)
		w.Header().Set(
			"X-Frame-Options", "DENY",
		)
		w.Header().Set(
			"Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self'; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data: blob:; "+
				"connect-src 'self'; "+
				"object-src 'none'; "+
				"base-uri 'none'; "+
				"frame-ancestors 'none'",
		)

		name := strings.TrimPrefix(clean, "/")

		if name != "" && name != "index.html" {
			if info, err := fs.Stat(root, name); err == nil &&
				!info.IsDir() {

				if strings.HasPrefix(name, "assets/") {
					w.Header().Set(
						"Cache-Control",
						"public, max-age=31536000, immutable",
					)
				} else {
					w.Header().Set("Cache-Control", "no-cache")
				}

				files.ServeHTTP(w, r)
				return
			}

			if path.Ext(name) != "" ||
				strings.HasPrefix(name, "assets/") {

				http.NotFound(w, r)
				return
			}
		}

		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		http.ServeContent(
			w,
			r,
			"index.html",
			time.Time{},
			bytes.NewReader(index),
		)
	})
}
