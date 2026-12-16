package omnibus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCharacterMetadataCompleteness(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		valid bool
	}{
		{
			"missing",
			`{"id":73959}`,
			false,
		},
		{
			"null",
			`{"id":73959,"characters":null}`,
			false,
		},
		{
			"explicit empty",
			`{"id":73959,"characters":[]}`,
			true,
		},
		{
			"populated",
			`{"id":73959,"characters":[{"id":145,"name":"Spider-Man"}]}`,
			true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						fmt.Fprint(w, tc.body)
					},
				),
			)

			defer server.Close()

			provider, err := NewMetronHashProvider(
				MetronConfig{
					Enabled:           true,
					BaseURL:           server.URL,
					APIToken:          "fixture-token",
					AllowInsecureHTTP: true,
					MaxRetries:        0,
				},
			)

			if err != nil {
				t.Fatal(err)
			}

			refs, err := provider.ListIssueCharacters(
				context.Background(), 73959,
			)

			if (err == nil) != tc.valid {
				t.Fatalf(
					"unexpected response: %+v %v",
					refs, err,
				)
			}
		})
	}
}

func TestMetadataOnlyIssueResolution(t *testing.T) {
	ambiguous := false
	seriesRequests := 0
	issueListRequests := 0

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/series/":
					seriesRequests++
					fmt.Fprint(w, `{
                        "count":1,
                        "next":null,
                        "results":[{
                            "id":5537,
                            "name":"Ultimate Spider-Man",
                            "year_began":2000,
                            "volume":1
                        }]
                    }`)

				case "/api/series/5537/issue_list/":
					issueListRequests++
					if ambiguous {
						fmt.Fprint(w, `[
                            {
                                "id":73959,
                                "number":"1",
                                "series":{
                                    "id":5537,
                                    "name":"Ultimate Spider-Man",
                                    "year_began":2000,
                                    "volume":1
                                }
                            },
                            {
                                "id":73960,
                                "number":"1",
                                "series":{
                                    "id":5537,
                                    "name":"Ultimate Spider-Man",
                                    "year_began":2000,
                                    "volume":1
                                }
                            }
                        ]`)
						return
					}

					fmt.Fprint(w, `[
                        {
                            "id":73959,
                            "number":"1",
                            "series":{
                                "id":5537,
                                "name":"Ultimate Spider-Man",
                                "year_began":2000,
                                "volume":1
                            }
                        },
                        {
                            "id":73960,
                            "number":"2",
                            "series":{
                                "id":5537,
                                "name":"Ultimate Spider-Man",
                                "year_began":2000,
                                "volume":1
                            }
                        }
                    ]`)

				default:
					http.NotFound(w, r)
				}
			},
		),
	)

	defer server.Close()

	provider, err := NewMetronHashProvider(
		MetronConfig{
			Enabled:           true,
			BaseURL:           server.URL,
			APIToken:          "fixture-token",
			AllowInsecureHTTP: true,
			MaxRetries:        0,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	year, volume := 2000, 1

	first := IssueReference{
		Series:    "Ultimate Spider-Man",
		Number:    "1",
		StartYear: &year,
		RunVolume: &volume,
	}

	second := first
	second.Number = "2"

	ctx := context.Background()

	ref, err := provider.ResolveIssueIdentity(
		ctx, first,
	)

	if err != nil ||
		ref.MetronID != 73959 ||
		ref.CoverHash != "" {
		t.Fatalf("standalone identity: %+v %v", ref, err)
	}

	cached, err := provider.ResolveIssueIdentity(ctx, second)

	if err != nil || cached.MetronID != 73960 {
		t.Fatalf("cached issue resolution: %+v %v", cached, err)
	}

	if seriesRequests != 1 || issueListRequests != 1 {
		t.Fatalf(
			"unexpected catalog requests: search=%d issues=%d",
			seriesRequests, issueListRequests,
		)
	}

	t.Log("Two standalone issues resolved using one catalog retrieval.")
	refs, err := provider.ResolveCollectionIdentities(
		ctx, []IssueReference{first, second},
	)

	if err != nil || len(refs) != 2 {
		t.Fatalf("collection identity: %+v %v", refs, err)
	}

	if refs[0].MetronID != 73959 ||
		refs[1].MetronID != 73960 {
		t.Fatal("incorrect resolved identities")
	}

	if _, err := provider.ResolveCollectionArtwork(
		ctx, []IssueReference{first, second},
	); err == nil {
		t.Fatal("artwork resolver accepted missing hashes")
	}

	ambiguous = true
	provider.identityCache.clear()

	if _, err := provider.ResolveIssueIdentity(
		ctx, first,
	); err == nil {
		t.Fatal("ambiguous issue identity accepted")
	}

	t.Log("Standalone and collection identities resolved without cover hashes.")
	t.Log("Artwork requirements preserved.")
	t.Log("Ambiguous issue identities rejected.")
}
