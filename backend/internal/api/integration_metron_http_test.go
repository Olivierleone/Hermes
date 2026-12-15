package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"hermes/internal/auth"
	"hermes/internal/database"
)

func TestMetronAuthenticatedEndpoints(t *testing.T) {
	directory := t.TempDir()

	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")
	t.Setenv("HERMES_PRIVATE_HTTP", "")
	t.Setenv("HERMES_INTEGRATION_LOOPBACK", "0")
	t.Setenv("HERMES_INTEGRATION_KEY_FILE",
		filepath.Join(directory, "integration.key"))
	t.Setenv("HERMES_METRON_ENABLED", "0")
	t.Setenv("HERMES_METRON_API_TOKEN", "")
	t.Setenv("HERMES_METRON_USERNAME", "")
	t.Setenv("HERMES_METRON_PASSWORD", "")
	t.Setenv("HERMES_METRON_BASE_URL", "https://metron.cloud")
	t.Setenv("HERMES_OMNIBUS_ARTWORK", "0")

	db, err := database.Open(
		filepath.Join(directory, "fixture.db"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	hash, err := auth.HashPassword("synthetic-password")
	if err != nil {
		t.Fatal(err)
	}

	if err := database.CreateFirstAdministrator(
		db, "admin", "owner", hash,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`
        INSERT INTO users(id,username,password_hash,role)
        VALUES('reader','reader',?,'reader')
    `, hash); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	New(db).Register(mux)

	const endpoint = "/api/settings/integrations/metron"
	const origin = "https://hermes.test"
	const fixtureToken = "fixture-secret-not-real"

	request := func(
		method, path string,
		payload any,
		cookie *http.Cookie,
		csrf, requestOrigin string,
		secure bool,
	) *httptest.ResponseRecorder {
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}

		r := httptest.NewRequest(
			method, origin+path, bytes.NewReader(body),
		)

		if !secure {
			r.TLS = nil
		}

		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", requestOrigin)
		r.Header.Set("X-Hermes-CSRF", csrf)

		if cookie != nil {
			r.AddCookie(cookie)
		}

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)

		if bytes.Contains(w.Body.Bytes(), []byte(fixtureToken)) {
			t.Fatal("Credential leaked in HTTP response")
		}

		return w
	}

	require := func(
		name string,
		response *httptest.ResponseRecorder,
		expected int,
	) {
		t.Helper()

		if response.Code != expected {
			t.Fatalf("%s: expected %d, received %d",
				name, expected, response.Code)
		}

		t.Log(name, "passed")
	}

	login := func(name string) (*http.Cookie, string) {
		w := request(
			"POST", "/api/auth/login",
			map[string]string{
				"username": name,
				"password": "synthetic-password",
			},
			nil, "", origin, true,
		)

		if w.Code != 200 {
			t.Fatalf("Fixture login failed: %d", w.Code)
		}

		var result struct {
			CSRF string `json:"csrf"`
		}

		if err := json.Unmarshal(
			w.Body.Bytes(), &result,
		); err != nil {
			t.Fatal(err)
		}

		cookies := w.Result().Cookies()

		if len(cookies) != 1 || result.CSRF == "" {
			t.Fatal("Invalid fixture session")
		}

		return cookies[0], result.CSRF
	}

	payload := map[string]any{
		"enabled":          true,
		"artworkEnabled":   true,
		"credentialAction": "replace",
		"credentials": map[string]string{
			"token": fixtureToken,
		},
	}

	for _, route := range []struct {
		method string
		path   string
	}{
		{"GET", endpoint},
		{"PUT", endpoint},
		{"POST", endpoint + "/test"},
	} {
		require(
			"Unauthenticated "+route.method,
			request(route.method, route.path,
				nil, nil, "", origin, true),
			401,
		)
	}

	admin, ac := login("owner")
	reader, rc := login("reader")

	require("Reader status denied",
		request("GET", endpoint,
			nil, reader, "", origin, true), 403)

	require("Reader configuration denied",
		request("PUT", endpoint,
			payload, reader, rc, origin, true), 403)

	require("Reader connection test denied",
		request("POST", endpoint+"/test",
			nil, reader, rc, origin, true), 403)

	require("Missing CSRF rejected",
		request("PUT", endpoint,
			payload, admin, "", origin, true), 403)

	require("Foreign origin rejected",
		request("PUT", endpoint,
			payload, admin, ac,
			"https://evil.test", true), 403)

	require("Unencrypted credential submission rejected",
		request("PUT", endpoint,
			payload, admin, ac, origin, false), 403)

	var count int

	if err := db.QueryRow(`
        SELECT COUNT(*) FROM metron_integration_settings
    `).Scan(&count); err != nil || count != 0 {
		t.Fatal("Rejected requests modified settings")
	}

	require("Administrator credential submission",
		request("PUT", endpoint,
			payload, admin, ac, origin, true), 200)

	response := request(
		"GET", endpoint, nil, admin, "", origin, true,
	)

	require("Administrator status access", response, 200)

	var status metronIntegrationStatus

	if err := json.Unmarshal(
		response.Body.Bytes(), &status,
	); err != nil {
		t.Fatal(err)
	}

	if !status.Configured ||
		!status.Enabled ||
		!status.ArtworkEnabled ||
		!status.CredentialEntryAllowed ||
		status.CredentialSource != "stored" {
		t.Fatal("Unexpected integration status")
	}

	settings, err := database.LoadMetronSettings(
		t.Context(), db,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(settings.EncryptedCredentials) == 0 ||
		bytes.Contains(
			settings.EncryptedCredentials,
			[]byte(fixtureToken),
		) {
		t.Fatal("Credentials were not encrypted")
	}

	require("Administrator credential removal",
		request("PUT", endpoint,
			map[string]any{
				"enabled":          false,
				"artworkEnabled":   false,
				"credentialAction": "remove",
			},
			admin, ac, origin, true), 200)

	require("Disabled connection test rejected",
		request("POST", endpoint+"/test",
			nil, admin, ac, origin, true), 409)

	settings, err = database.LoadMetronSettings(
		t.Context(), db,
	)

	if err != nil ||
		settings.Enabled ||
		settings.CredentialSource != "none" ||
		len(settings.EncryptedCredentials) != 0 {
		t.Fatal("Credential removal was not persisted")
	}

	t.Log("METRON AUTHENTICATED ENDPOINT SECURITY PASSED")
}
