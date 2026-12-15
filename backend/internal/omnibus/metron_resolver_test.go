package omnibus

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMetronResolverMultipleSeries(t *testing.T) {
	requests := 0

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requests++

			w.Header().Set(
				"Content-Type", "application/json",
			)

			switch r.URL.Path {
			case "/api/series/":
				switch r.URL.Query().Get("name") {
				case "Example":
					w.Write([]byte(`{
                        "count": 2,
                        "next": null,
                        "results": [
                            {"id": 10, "display_name": "Example (2020)"},
                            {"id": 20, "display_name": "Example (2020)"}
                        ]
                    }`))

				case "Another Series":
					w.Write([]byte(`{
                        "count": 1,
                        "next": null,
                        "results": [
                            {"id": 30, "display_name": "Another Series (2021)"}
                        ]
                    }`))

				default:
					t.Errorf("Unexpected series query")
					w.WriteHeader(400)
				}

			case "/api/series/10/issue_list/":
				w.Write([]byte(`[
                    {
                        "id": 100,
                        "number": "1",
                        "cover_hash": "0000000000000000",
                        "series": {
                            "id": 10,
                            "name": "Example",
                            "volume": 1,
                            "year_began": 2020
                        }
                    }
                ]`))

			case "/api/series/20/issue_list/":
				w.Write([]byte(`[
                    {
                        "id": 200,
                        "number": "1",
                        "cover_hash": "ffffffffffffffff",
                        "series": {
                            "id": 20,
                            "name": "Example",
                            "volume": 2,
                            "year_began": 2020
                        }
                    }
                ]`))

			case "/api/series/30/issue_list/":
				w.Write([]byte(`[
                    {
                        "id": 300,
                        "number": "1",
                        "cover_hash": "aaaaaaaaaaaaaaaa",
                        "series": {
                            "id": 30,
                            "name": "Another Series",
                            "volume": 1,
                            "year_began": 2021
                        }
                    }
                ]`))

			default:
				t.Errorf("Unexpected request: %s", r.URL.Path)
				w.WriteHeader(404)
			}
		},
	))

	defer server.Close()

	provider, err := NewMetronHashProvider(MetronConfig{
		Enabled:           true,
		BaseURL:           server.URL,
		APIToken:          "fixture-token",
		AllowInsecureHTTP: true,
		RequestsPerMinute: 20,
		DailyLimit:        5000,
		MaxRetries:        0,
		HTTPClient:        server.Client(),
	})

	if err != nil {
		t.Fatal(err)
	}

	year2020, year2021 := 2020, 2021
	volume1, volume2 := 1, 2

	contents := []IssueReference{
		{
			Series:    "Example",
			Number:    "1",
			StartYear: &year2020,
			RunVolume: &volume2,
		},
		{
			Series:    "Another Series",
			Number:    "1",
			StartYear: &year2021,
			RunVolume: &volume1,
		},
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)

	defer cancel()

	refs, err := provider.ResolveCollectionArtwork(
		ctx, contents,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(refs) != 2 ||
		refs[0].MetronID != 200 ||
		refs[1].MetronID != 300 {
		t.Fatal("Incorrect series resolution", refs)
	}

	if requests != 5 {
		t.Fatal("Unexpected request count", requests)
	}

	t.Log("Correct series volume selected.")
	t.Log("Multi-series collection resolved.")
	t.Log("External references:", len(refs))
	t.Log("HTTP requests:", requests)
}

func TestMetronResolverRejectsIncompleteIdentity(t *testing.T) {
	_, err := planMetronCollection(
		[]IssueReference{
			{Series: "Example", Number: "1"},
			{Series: "Example", Number: "2"},
		},
	)

	if err == nil {
		t.Fatal("Incomplete identity was accepted")
	}

	t.Log("Incomplete series metadata rejected.")
}

func TestMetronResolverRejectsDuplicateContents(t *testing.T) {
	year, volume := 2020, 1

	issue := IssueReference{
		Series:    "Example",
		Number:    "1",
		StartYear: &year,
		RunVolume: &volume,
	}

	_, err := planMetronCollection(
		[]IssueReference{issue, issue},
	)

	if err == nil {
		t.Fatal("Duplicate collection contents accepted")
	}

	t.Log("Duplicate collection issue rejected.")
}
