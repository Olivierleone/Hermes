package omnibus

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetronSeriesReferences(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/series/5537/issue_list/" {
				w.WriteHeader(http.StatusNotFound)
				return
			}

			if r.Header.Get("Authorization") != "Bearer fixture-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			w.Header().Set("Content-Type", "application/json")

			_, _ = w.Write([]byte(`[
                {
                    "id": 100,
                    "number": "1",
                    "gcd_id": 123,
                    "cover_hash": "0000000000000001",
                    "series": {
                        "id": 5537,
                        "name": "Example",
                        "volume": 1,
                        "year_began": 2000
                    }
                },
                {
                    "id": 101,
                    "number": "2",
                    "cover_hash": "0000000000000002",
                    "series": {
                        "id": 5537,
                        "name": "Example",
                        "volume": 1,
                        "year_began": 2000
                    }
                }
            ]`))
		},
	))

	defer server.Close()

	provider, err := NewMetronHashProvider(MetronConfig{
		Enabled:           true,
		BaseURL:           server.URL,
		APIToken:          "fixture-token",
		AllowInsecureHTTP: true,
		MaxRetries:        0,
		ResolveGCDIdentity: func(id string) (string, bool) {
			if id == "123" {
				return "canonical-123", true
			}
			return "", false
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	refs, err := provider.ListSeriesReferences(
		context.Background(), 5537,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(refs) != 2 {
		t.Fatal("Expected both references")
	}

	if refs[0].CanonicalID != "canonical-123" {
		t.Fatal("Existing canonical identity not resolved")
	}

	if refs[1].CanonicalID != "" {
		t.Fatal("Unmapped identity incorrectly accepted")
	}

	if refs[1].MetronID != 101 ||
		refs[1].CoverHash == "" ||
		refs[1].StartYear != 2000 ||
		refs[1].RunVolume != 1 {
		t.Fatal("Unmapped reference metadata lost")
	}

	t.Log("Existing canonical mapping preserved.")
	t.Log("Unmapped Metron reference retained as external evidence.")
	t.Log("Series metadata and cover hashes preserved.")
}

func TestMetronSeriesRejectsWrongSeries(t *testing.T) {
	provider := &MetronHashProvider{}

	_, err := provider.decodeSeriesReferences(
		[]byte(`[
            {
                "id": 100,
                "number": "1",
                "series": {"id": 999, "name": "Other"}
            }
        ]`),
		5537,
	)

	if err == nil {
		t.Fatal("Wrong series accepted")
	}
}

func TestMetronSeriesRejectsIncompletePagination(t *testing.T) {
	provider := &MetronHashProvider{}

	_, err := provider.decodeSeriesReferences(
		[]byte(`{"count":40,"next":"next-page","results":[]}`),
		5537,
	)

	if err == nil {
		t.Fatal("Incomplete series accepted")
	}
}
