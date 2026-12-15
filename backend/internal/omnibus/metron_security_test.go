package omnibus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestMetronRedirectCredentialProtection(t *testing.T) {
	var externalCalls atomic.Int32

	external := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			externalCalls.Add(1)
			w.WriteHeader(http.StatusOK)
		},
	))
	defer external.Close()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(
				w, r, external.URL,
				http.StatusTemporaryRedirect,
			)
		},
	))
	defer server.Close()

	provider, err := NewMetronHashProvider(MetronConfig{
		Enabled:           true,
		BaseURL:           server.URL,
		APIToken:          "synthetic-test-token",
		AllowInsecureHTTP: true,
		MaxRetries:        0,
	})

	if err != nil {
		t.Fatal(err)
	}

	_, err = provider.ListSeriesReferences(
		context.Background(), 10,
	)

	if err == nil {
		t.Fatal("HTTP redirect accepted")
	}

	if externalCalls.Load() != 0 {
		t.Fatal("External redirect destination contacted")
	}

	t.Log("HTTP redirect rejected before external contact.")
}

func TestMetronPaginationSecurity(t *testing.T) {
	cases := []struct {
		name string
		next string
	}{
		{"external host", "https://external.invalid/api/series/10/issue_list/?page=2"},
		{"different endpoint", "/api/series/99/issue_list/?page=2"},
		{"pagination loop", "/api/series/10/issue_list/"},
		{"userinfo", "https://user@external.invalid/api/series/10/issue_list/"},
		{"fragment", "/api/series/10/issue_list/?page=2#fragment"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)

					fmt.Fprintf(w, `{
                        "count":2,
                        "next":%q,
                        "results":[{
                            "id":1,
                            "number":"1",
                            "series":{"id":10,"name":"Example"}
                        }]
                    }`, tc.next)
				},
			))
			defer server.Close()

			provider, err := NewMetronHashProvider(MetronConfig{
				Enabled:           true,
				BaseURL:           server.URL,
				APIToken:          "fixture-token",
				AllowInsecureHTTP: true,
				MaxRetries:        0,
			})

			if err != nil {
				t.Fatal(err)
			}

			_, err = provider.ListSeriesReferences(
				context.Background(), 10,
			)

			if err == nil {
				t.Fatal("Unsafe pagination accepted")
			}

			if requests.Load() != 1 {
				t.Fatal("Unexpected additional request")
			}

			t.Log("Unsafe pagination rejected.")
		})
	}
}

func TestMetronPaginationSuccess(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)

			if r.URL.Query().Get("page") == "2" {
				fmt.Fprint(w, `{
                    "count":2,
                    "next":null,
                    "results":[{
                        "id":2,
                        "number":"2",
                        "series":{"id":10,"name":"Example"}
                    }]
                }`)
				return
			}

			fmt.Fprint(w, `{
                "count":2,
                "next":"?page=2",
                "results":[{
                    "id":1,
                    "number":"1",
                    "series":{"id":10,"name":"Example"}
                }]
            }`)
		},
	))
	defer server.Close()

	provider, err := NewMetronHashProvider(MetronConfig{
		Enabled:           true,
		BaseURL:           server.URL,
		APIToken:          "fixture-token",
		AllowInsecureHTTP: true,
		MaxRetries:        0,
	})

	if err != nil {
		t.Fatal(err)
	}

	refs, err := provider.ListSeriesReferences(
		context.Background(), 10,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(refs) != 2 || requests.Load() != 2 ||
		refs[0].MetronID != 1 || refs[1].MetronID != 2 {
		t.Fatal("Pagination results incorrect")
	}

	t.Log("Valid same-endpoint pagination preserved.")
}
