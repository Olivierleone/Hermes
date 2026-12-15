package omnibus

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetronProviderIsDisabledAndRequiresCredentials(t *testing.T) {
	if provider, err := NewMetronHashProvider(MetronConfig{}); provider != nil || !errors.Is(err, ErrMetronDisabled) {
		t.Fatalf("disabled provider was created: %v", err)
	}
	if _, err := NewMetronHashProvider(MetronConfig{Enabled: true, BaseURL: "https://metron.test"}); !errors.Is(err, ErrMetronCredentials) {
		t.Fatalf("missing credentials were accepted: %v", err)
	}
	if _, err := NewMetronHashProvider(MetronConfig{Enabled: true, BaseURL: "http://metron.test", Username: "u", Password: "p"}); !errors.Is(err, ErrMetronInsecureURL) {
		t.Fatalf("insecure URL was accepted: %v", err)
	}
}

func TestMetronProviderMapsOnlyExistingCanonicalIdentities(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("limit") == "1" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"results":[]}`))
			return
		}
		if r.URL.Query().Get("cover_hash_near") != "0000000000000000" || r.URL.Query().Get("cover_hash_max_distance") != "10" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:secret"))
		if r.Header.Get("Authorization") != wantAuth {
			t.Fatalf("credentials were not sent over the configured transport")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"gcd_id":"123","cover_hash":"0000000000000001"},{"gcd_id":"unmapped","cover_hash":"0000000000000002"}]}`))
	}))
	defer server.Close()
	provider, err := NewMetronHashProvider(MetronConfig{
		Enabled: true, BaseURL: server.URL, Username: "user", Password: "secret", AllowInsecureHTTP: true,
		MaxRetries: 0, ResolveGCDIdentity: func(id string) (string, bool) {
			if id == "123" {
				return "gcd-issue-123", true
			}
			return "", false
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := provider.TestConnectivity(context.Background()); err != nil {
		t.Fatalf("connectivity test failed: %v", err)
	}
	items, err := provider.SearchByCoverHash(context.Background(), "0000000000000000", 10)
	if err != nil || len(items) != 1 || items[0].CanonicalIssueID != "gcd-issue-123" || !items[0].Verified {
		t.Fatalf("unexpected mapped references: %+v %v", items, err)
	}
}

func TestMetronProviderUsesBearerTokenWithoutLoggingOrBasicFallback(t *testing.T) {
	const token = "metron-secret-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Fatalf("authorization = %q, want bearer token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer server.Close()
	provider, err := NewMetronHashProvider(MetronConfig{
		Enabled: true, BaseURL: server.URL, APIToken: token,
		Username: "ignored", Password: "ignored", AllowInsecureHTTP: true, MaxRetries: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.SearchByCoverHash(context.Background(), "0000000000000000", 10); err != nil {
		t.Fatal(err)
	}
}

func TestMetronProviderErrorsNeverIncludeBearerToken(t *testing.T) {
	const token = "secret-that-must-not-appear"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(token))
	}))
	defer server.Close()
	provider, err := NewMetronHashProvider(MetronConfig{Enabled: true, BaseURL: server.URL, APIToken: token, AllowInsecureHTTP: true, MaxRetries: 0})
	if err != nil {
		t.Fatal(err)
	}
	_, err = provider.SearchByCoverHash(context.Background(), "0000000000000000", 10)
	if err == nil || strings.Contains(err.Error(), token) {
		t.Fatalf("credential leaked through error: %v", err)
	}
}

func TestLoadMetronConfigIsDisabledByDefaultAndBoundsLimits(t *testing.T) {
	t.Setenv("HERMES_METRON_ENABLED", "")
	t.Setenv("HERMES_METRON_BASE_URL", "")
	t.Setenv("HERMES_METRON_REQUESTS_PER_MINUTE", "999")
	t.Setenv("HERMES_METRON_DAILY_LIMIT", "0")
	t.Setenv("HERMES_METRON_API_TOKEN", "token-from-env")
	config := LoadMetronConfig()
	if config.Enabled || config.BaseURL == "" || config.APIToken != "token-from-env" || config.RequestsPerMinute != 20 || config.DailyLimit != 5000 {
		t.Fatalf("unexpected default Metron config: %+v", config)
	}
}

func TestDecodeMetronIDAcceptsStringAndNumber(t *testing.T) {
	if got := decodeMetronID([]byte(`"123"`)); got != "123" {
		t.Fatalf("string ID = %q", got)
	}
	if got := decodeMetronID([]byte(`123`)); got != "123" {
		t.Fatalf("numeric ID = %q", got)
	}
}

func TestMetronProviderHandlesOutageAnd429(t *testing.T) {
	tests := []struct {
		name   string
		status int
		header string
		want   error
	}{
		{name: "outage", status: http.StatusServiceUnavailable, want: nil},
		{name: "rate", status: http.StatusTooManyRequests, header: "0", want: ErrMetronRateLimited},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if test.header != "" {
					w.Header().Set("Retry-After", test.header)
				}
				w.WriteHeader(test.status)
			}))
			defer server.Close()
			provider, err := NewMetronHashProvider(MetronConfig{Enabled: true, BaseURL: server.URL, Username: "u", Password: "p", AllowInsecureHTTP: true, MaxRetries: 0})
			if err != nil {
				t.Fatal(err)
			}
			_, err = provider.SearchByCoverHash(context.Background(), "0000000000000000", 10)
			if test.want != nil && !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			if test.want == nil && (err == nil || !strings.Contains(err.Error(), "503")) {
				t.Fatalf("outage error = %v", err)
			}
		})
	}
}

func TestMetronProviderRateLimiterStopsBeforeSecondRequest(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	provider, err := NewMetronHashProvider(MetronConfig{Enabled: true, BaseURL: server.URL, Username: "u", Password: "p", AllowInsecureHTTP: true, RequestsPerMinute: 1, MaxRetries: 0})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = provider.SearchByCoverHash(context.Background(), "0000000000000000", 10)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	_, err = provider.SearchByCoverHash(ctx, "0000000000000000", 10)
	if !errors.Is(err, context.DeadlineExceeded) || calls != 1 {
		t.Fatalf("limiter did not bound requests: calls=%d err=%v", calls, err)
	}
}
