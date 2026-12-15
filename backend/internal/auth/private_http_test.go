package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrivateHTTPOrigins(t *testing.T) {
	t.Setenv("HERMES_PRIVATE_HTTP", "1")
	t.Setenv("HERMES_DEV_HTTP", "")
	t.Setenv("HERMES_HTTP_ORIGINS", "")

	cases := []struct {
		origin string
		valid  bool
	}{
		{"http://192.168.2.19:8100", true},
		{"http://100.70.20.10:8100", true},
		{"http://127.0.0.1:8100", true},
		{"http://8.8.8.8:8100", false},
		{"http://example.com:8100", false},
		{"http://192.168.2.19:8100/path", false},
		{"http://192.168.2.19:8100?x=1", false},
		{"https://192.168.2.19:8100", false},
		{"", false},
	}

	for _, tc := range cases {
		t.Setenv("HERMES_PUBLIC_ORIGIN", tc.origin)
		_, err := PrivateHTTPOrigins()

		if (err == nil) != tc.valid {
			t.Errorf("origin %q: unexpected validation result", tc.origin)
		}
	}

	t.Setenv("HERMES_PUBLIC_ORIGIN", "http://192.168.2.19:8100")
	t.Setenv("HERMES_HTTP_ORIGINS", "http://100.70.20.10:8100")

	origins, err := PrivateHTTPOrigins()
	if err != nil || len(origins) != 2 {
		t.Fatal("multiple private origins failed")
	}

	t.Setenv("HERMES_DEV_HTTP", "1")
	if _, err := PrivateHTTPOrigins(); err == nil {
		t.Fatal("conflicting HTTP modes accepted")
	}
}

func TestGuardPrivateHTTP(t *testing.T) {
	handler := GuardPrivateHTTP(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(200)
		}),
		map[string]struct{}{
			"http://192.168.2.19:8100": {},
			"http://100.70.20.10:8100": {},
		},
	)

	cases := []struct {
		host string
		peer string
		want int
	}{
		{"192.168.2.19:8100", "192.168.2.50:1234", 200},
		{"100.70.20.10:8100", "100.90.20.10:1234", 200},
		{"192.168.2.19:8100", "8.8.8.8:1234", 403},
		{"unknown.example:8100", "192.168.2.50:1234", 403},
		{"192.168.2.19:8100", "100.128.0.1:1234", 403},
	}

	for _, tc := range cases {
		request := httptest.NewRequest("GET", "/", nil)
		request.Host = tc.host
		request.RemoteAddr = tc.peer

		// Forwarded headers must not override the real peer.
		request.Header.Set("X-Forwarded-For", "192.168.2.50")

		result := httptest.NewRecorder()
		handler.ServeHTTP(result, request)

		if result.Code != tc.want {
			t.Errorf("%s / %s: got %d want %d",
				tc.host, tc.peer, result.Code, tc.want)
		}
	}
}
