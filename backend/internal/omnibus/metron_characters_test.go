package omnibus

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetronCharacterMetadata(t *testing.T) {
	requests := 0

	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			requests++

			if r.Header.Get("Authorization") != "Bearer test-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			w.Header().Set("Content-Type", "application/json")

			switch r.URL.Path {
			case "/api/issue/42/":
				w.Write([]byte(`{
                    "id":42,
                    "characters":[
                        {"id":7,"name":"Spider-Man"},
                        {"id":8,"name":"Green Goblin"},
                        {"id":7,"name":"Spider-Man"}
                    ]
                }`))

			case "/api/character/7/":
				w.Write([]byte(`{
                    "id":7,
                    "name":"Spider-Man",
                    "image":"https://example.invalid/spider-man.jpg"
                }`))

			case "/api/character/8/":
				w.Write([]byte(`{
                    "id":8,
                    "name":"Green Goblin",
                    "image":null
                }`))

			case "/api/character/9/":
				w.Write([]byte(`{
                    "id":99,
                    "name":"Wrong identity"
                }`))

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}),
	)

	defer server.Close()

	provider, err := NewMetronHashProvider(MetronConfig{
		Enabled:           true,
		BaseURL:           server.URL,
		APIToken:          "test-token",
		AllowInsecureHTTP: true,
		RequestsPerMinute: 20,
		DailyLimit:        100,
	})

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	refs, err := provider.ListIssueCharacters(ctx, 42)

	if err != nil {
		t.Fatal(err)
	}

	if len(refs) != 2 {
		t.Fatalf("expected two unique characters: %+v", refs)
	}

	details, err := provider.GetCharacterDetails(ctx, 7)

	if err != nil {
		t.Fatal(err)
	}

	if details.ID != 7 || details.Image == "" {
		t.Fatalf("invalid character details: %+v", details)
	}

	missing, err := provider.GetCharacterDetails(ctx, 8)

	if err != nil || missing.Image != "" {
		t.Fatalf("missing artwork should be allowed: %+v %v", missing, err)
	}

	if _, err := provider.GetCharacterDetails(ctx, 9); err == nil {
		t.Fatal("identity mismatch accepted")
	}

	if _, err := provider.GetCharacterDetails(ctx, 0); err == nil {
		t.Fatal("invalid character ID accepted")
	}

	if requests != 4 {
		t.Fatalf("unexpected request count: %d", requests)
	}
}

func TestMetronCharacterMetadataDisabled(t *testing.T) {
	var provider *MetronHashProvider

	if _, err := provider.ListIssueCharacters(
		context.Background(), 42,
	); err != ErrMetronDisabled {
		t.Fatalf("expected disabled provider: %v", err)
	}

	if _, err := provider.GetCharacterDetails(
		context.Background(), 7,
	); err != ErrMetronDisabled {
		t.Fatalf("expected disabled provider: %v", err)
	}
}
