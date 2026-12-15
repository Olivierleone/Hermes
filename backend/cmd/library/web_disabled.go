//go:build !hermes_web

package main

import "net/http"

// Backend-only builds retain their existing behavior.
func withWebFrontend(api http.Handler) http.Handler {
	return api
}
