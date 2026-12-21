package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/auth"
	"hermes/internal/database"
	"hermes/internal/offline"
)

func statisticsHTTPFixture(t *testing.T) (
	*API,
	*http.ServeMux,
	map[string]string,
) {
	t.Helper()

	db, err := database.Open(filepath.Join(
		t.TempDir(), "library.sqlite",
	))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`
INSERT INTO users(id,username,password_hash,role)
VALUES
    ('atlas-a','alpha','fixture','reader'),
    ('atlas-b','beta','fixture','reader');

INSERT INTO books (
    id,title,path,relative_path,format,
    size,modified,page_count,available,library_id
)
VALUES (
    'atlas-collection','Fixture Collection',
    '/fixture/collection.cbz','collection.cbz',
    'cbz',5000,100,200,1,'default'
);

INSERT INTO collected_editions (
    book_id,source,reference,source_modified,source_size
)
VALUES ('atlas-collection','fixture','fixture',100,5000);

INSERT INTO collected_edition_issues (
    book_id,position,match_key,reference_json
)
VALUES (
    'atlas-collection',1,'fixture-issue',
    '{"series":"The X-Men","number":"1","numberKind":"issue","publisher":"Marvel Comics","startYear":1963,"publicationYear":1963}'
);

INSERT INTO user_reading_progress (
    user_id,book_id,current_page,completed
)
VALUES
    ('atlas-a','atlas-collection',200,1),
    ('atlas-b','atlas-collection',17,0);
`)
	if err != nil {
		t.Fatal(err)
	}

	catalogPath := filepath.Join(
		t.TempDir(), "catalog.sqlite",
	)

	catalog, err := sql.Open("sqlite", catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	defer catalog.Close()

	_, err = catalog.Exec(`
CREATE TABLE metadata_info (
    key TEXT PRIMARY KEY,
    value TEXT
);

INSERT INTO metadata_info VALUES
    ('schema_version','1'),
    ('snapshot_date','fixture'),
    ('source','Grand Comics Database'),
    ('reality_catalog_version','1');

CREATE TABLE reality_catalog (
    id INTEGER PRIMARY KEY,
    franchise TEXT,
    name TEXT,
    designation TEXT,
    publication_year INTEGER,
    publication_year_uncertain INTEGER
);

CREATE TABLE reality_issues (
    reality_id INTEGER,
    issue_id INTEGER,
    series_id INTEGER,
    series_name TEXT,
    issue_number TEXT,
    series_start_year INTEGER,
    publisher TEXT,
    publication_date TEXT,
    PRIMARY KEY(reality_id,issue_id)
);

INSERT INTO reality_catalog VALUES
    (1,'marvel','Main reality','Earth-616',1961,0),
    (2,'marvel','Empty reality','Earth-999',NULL,0);

INSERT INTO reality_issues VALUES
    (1,100,1,'The X-Men','1',1963,'Marvel','1963-01-01'),
    (1,101,1,'The X-Men','99',1963,'Marvel','1975-01-01');
`)
	if err != nil {
		t.Fatal(err)
	}

	if err := catalog.Close(); err != nil {
		t.Fatal(err)
	}

	provider, err := offline.Open(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { provider.Close() })

	tokens := make(map[string]string)

	for _, account := range []string{"atlas-a", "atlas-b"} {
		token, _, err := auth.NewSession(
			db, account, time.Now(),
		)
		if err != nil {
			t.Fatal(err)
		}
		tokens[account] = token
	}

	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")

	handler := New(db)
	handler.SetOfflineProvider(provider)
	t.Cleanup(func() { handler.cache.Close() })

	mux := http.NewServeMux()
	handler.Register(mux)

	return handler, mux, tokens
}

func statisticsHTTPRequest(
	mux *http.ServeMux,
	path, account, token string,
) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, path, nil)

	if token != "" {
		r.AddCookie(&http.Cookie{
			Name:  "__Host-hermes",
			Value: token,
		})
	}

	if account != "" {
		r.Header.Set("X-Hermes-Account", account)
	}

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	return w
}

func decodeStatisticsHTTP(
	t *testing.T,
	w *httptest.ResponseRecorder,
) RealityStatistics {
	t.Helper()

	if w.Code != http.StatusOK {
		t.Fatalf("unexpected HTTP response: %d %s",
			w.Code, w.Body.String())
	}

	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("account-specific statistics may be cached")
	}

	var result RealityStatistics

	if err := json.Unmarshal(
		w.Body.Bytes(), &result,
	); err != nil {
		t.Fatal(err)
	}

	if err := result.validate(); err != nil {
		t.Fatal(err)
	}

	return result
}

func TestRealityStatisticsHTTPAccounts(t *testing.T) {
	_, mux, tokens := statisticsHTTPFixture(t)

	expected := RealityStatistics{
		RealityID:       1,
		Total:           2,
		Owned:           1,
		Collected:       1,
		ProgressUnknown: 1,
		Missing:         1,
	}

	for _, account := range []string{"atlas-a", "atlas-b"} {
		w := statisticsHTTPRequest(
			mux, "/api/realities/1/statistics",
			account, tokens[account],
		)

		result := decodeStatisticsHTTP(t, w)

		if result != expected {
			t.Fatalf("account %s: got %+v want %+v",
				account, result, expected)
		}
	}
}

func TestRealityStatisticsHTTPEmpty(t *testing.T) {
	_, mux, tokens := statisticsHTTPFixture(t)

	w := statisticsHTTPRequest(
		mux, "/api/realities/2/statistics",
		"atlas-a", tokens["atlas-a"],
	)

	result := decodeStatisticsHTTP(t, w)

	if result != (RealityStatistics{RealityID: 2}) {
		t.Fatalf("unexpected empty reality: %+v", result)
	}
}

func TestRealityStatisticsHTTPErrors(t *testing.T) {
	handler, mux, tokens := statisticsHTTPFixture(t)

	tests := []struct {
		name    string
		path    string
		account string
		token   string
		status  int
	}{
		{"Anonymous", "/api/realities/1/statistics",
			"", "", 401},
		{"WrongAccount", "/api/realities/1/statistics",
			"atlas-b", tokens["atlas-a"], 401},
		{"InvalidID", "/api/realities/invalid/statistics",
			"atlas-a", tokens["atlas-a"], 400},
		{"ZeroID", "/api/realities/0/statistics",
			"atlas-a", tokens["atlas-a"], 400},
		{"NegativeID", "/api/realities/-1/statistics",
			"atlas-a", tokens["atlas-a"], 400},
		{"MissingReality", "/api/realities/999/statistics",
			"atlas-a", tokens["atlas-a"], 404},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w := statisticsHTTPRequest(
				mux, test.path, test.account, test.token,
			)

			if w.Code != test.status {
				t.Fatalf("got %d want %d: %s",
					w.Code, test.status, w.Body.String())
			}
		})
	}

	// A failed lookup must release the calculation slot.
	decodeStatisticsHTTP(t, statisticsHTTPRequest(
		mux, "/api/realities/1/statistics",
		"atlas-a", tokens["atlas-a"],
	))

	handler.SetOfflineProvider(nil)

	w := statisticsHTTPRequest(
		mux, "/api/realities/1/statistics",
		"atlas-a", tokens["atlas-a"],
	)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing catalog returned %d", w.Code)
	}
}

func TestRealityStatisticsHTTPBusy(t *testing.T) {
	_, mux, tokens := statisticsHTTPFixture(t)

	select {
	case realityStatisticsSlot <- struct{}{}:
	default:
		t.Fatal("statistics slot already occupied")
	}

	func() {
		defer func() { <-realityStatisticsSlot }()

		w := statisticsHTTPRequest(
			mux, "/api/realities/1/statistics",
			"atlas-a", tokens["atlas-a"],
		)

		if w.Code != http.StatusServiceUnavailable ||
			w.Header().Get("Retry-After") != "2" {
			t.Fatalf("unexpected busy response: %d %s",
				w.Code, w.Body.String())
		}
	}()

	decodeStatisticsHTTP(t, statisticsHTTPRequest(
		mux, "/api/realities/1/statistics",
		"atlas-a", tokens["atlas-a"],
	))

	if len(realityStatisticsSlot) != 0 {
		t.Fatal("successful calculation retained slot")
	}
}

func TestRealityStatisticsHTTPStandaloneProgress(t *testing.T) {
	handler, mux, tokens := statisticsHTTPFixture(t)

	_, err := handler.db.Exec(`
INSERT INTO books (
    id,title,path,relative_path,format,
    size,modified,page_count,available,library_id
)
VALUES (
    'atlas-standalone','The X-Men #99',
    '/fixture/x-men-99.cbz','x-men-99.cbz',
    'cbz',3000,200,24,1,'default'
);

INSERT INTO book_metadata (
    book_id,source_modified,source_size,
    series,number,year,publisher
)
VALUES (
    'atlas-standalone',200,3000,
    'The X-Men','99',1975,'Marvel'
);

INSERT INTO series (
    id,library_id,name,publisher,start_year
)
VALUES (
    'atlas-xmen-1963','default',
    'The X-Men','Marvel',1963
);

INSERT INTO book_series_context (
    book_id,number_kind,folder_name,folder_path,
    series_start_year,series_end_year,run_volume,
    warnings,source_modified,source_size
)
VALUES (
    'atlas-standalone','issue','The X-Men (1963)',
    '/fixture/The X-Men (1963)',
    1963,NULL,NULL,'[]',200,3000
);

INSERT INTO series_books (
    book_id,series_id,source_modified,source_size
)
VALUES (
    'atlas-standalone','atlas-xmen-1963',200,3000
);

INSERT INTO user_reading_progress (
    user_id,book_id,current_page,completed
)
VALUES
    ('atlas-a','atlas-standalone',24,1),
    ('atlas-b','atlas-standalone',8,0);
`)
	if err != nil {
		t.Fatal(err)
	}

	read := func(account string) RealityStatistics {
		t.Helper()

		return decodeStatisticsHTTP(t, statisticsHTTPRequest(
			mux,
			"/api/realities/1/statistics",
			account,
			tokens[account],
		))
	}

	expectedA := RealityStatistics{
		RealityID:       1,
		Total:           2,
		Owned:           2,
		Standalone:      1,
		Collected:       1,
		Completed:       1,
		ProgressUnknown: 1,
	}

	expectedB := expectedA
	expectedB.Completed = 0
	expectedB.InProgress = 1

	if actual := read("atlas-a"); actual != expectedA {
		t.Fatalf("account A: got %+v want %+v",
			actual, expectedA)
	}

	if actual := read("atlas-b"); actual != expectedB {
		t.Fatalf("account B: got %+v want %+v",
			actual, expectedB)
	}

	if err := database.ResetProgressForUser(
		"atlas-b", handler.db, "atlas-standalone",
	); err != nil {
		t.Fatal(err)
	}

	expectedB.InProgress = 0
	expectedB.Unread = 1

	if actual := read("atlas-b"); actual != expectedB {
		t.Fatalf("reset account B: got %+v want %+v",
			actual, expectedB)
	}

	if actual := read("atlas-a"); actual != expectedA {
		t.Fatalf("account A affected by account B reset: %+v",
			actual)
	}

	t.Log("Standalone ownership shared correctly.")
	t.Log("Reading completion isolated by account.")
	t.Log("Progress reset isolated by account.")
	t.Log("Collected issue progress remains unknown.")
}
