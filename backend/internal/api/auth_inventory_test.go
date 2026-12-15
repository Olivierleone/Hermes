package api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"hermes/internal/database"
)

// Enumerate registrations so newly added media/API routes cannot escape this check.
func TestEveryRegisteredPrivateRouteRequiresSession(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "fixture.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")
	mux := http.NewServeMux()
	New(db).Register(mux)
	count := 0
	for _, name := range []string{"library_api.go", "timeline_api.go", "universe_api.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 1 {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "HandleFunc" {
				return true
			}
			literal, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				return true
			}
			pattern, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			parts := strings.SplitN(pattern, " ", 2)
			if len(parts) != 2 || parts[1] == "/api/health" {
				return true
			}
			path := parts[1]
			for strings.Contains(path, "{") {
				start := strings.Index(path, "{")
				end := strings.Index(path, "}")
				path = path[:start] + "fixture" + path[end+1:]
			}
			w := httptest.NewRecorder()
			r := httptest.NewRequest(parts[0], path, nil)
			r.Header.Set("If-None-Match", "*")
			mux.ServeHTTP(w, r)
			if w.Code != 401 {
				t.Errorf("%s returned %d", pattern, w.Code)
			}
			count++
			return true
		})
	}
	if count < 50 {
		t.Fatalf("incomplete route inventory: %d", count)
	}
}
