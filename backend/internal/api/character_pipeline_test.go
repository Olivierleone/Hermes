package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"hermes/internal/auth"
	"hermes/internal/characterindex"
	"hermes/internal/database"
	"hermes/internal/omnibus"
)

type pipelineCharacterProvider struct {
	lists   int
	details int
}

func (p *pipelineCharacterProvider) ListIssueCharacters(
	ctx context.Context,
	issueID int,
) ([]omnibus.MetronCharacterReference, error) {
	p.lists++

	return []omnibus.MetronCharacterReference{
		{ID: 145, Name: "Spider-Man"},
		{ID: 595, Name: "Aunt May"},
	}, nil
}

func (p *pipelineCharacterProvider) GetCharacterDetails(
	ctx context.Context,
	id int,
) (omnibus.MetronCharacterDetails, error) {
	p.details++

	return omnibus.MetronCharacterDetails{
		ID:    id,
		Name:  "Fixture character",
		Image: "https://static.metron.cloud/fixture.jpg",
	}, nil
}

func TestIntegratedCharacterPipeline(t *testing.T) {
	ctx := context.Background()

	filename := filepath.Join(
		t.TempDir(), "pipeline.sqlite",
	)

	db, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer func() { db.Close() }()

	must := func(err error) {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}
	}

	_, err = db.Exec(`
        INSERT INTO books (
            id,title,path,relative_path,
            format,size,modified,page_count
        ) VALUES (
            'pipeline','Ultimate Spider-Man #1',
            'pipeline.cbz','pipeline.cbz',
            'cbz',100,200,45
        )
    `)

	must(err)

	year, volume := 2000, 1

	source := characterindex.DiscoverySource{
		BookID:   "pipeline",
		Modified: 200,
		Size:     100,
		References: []omnibus.IssueReference{
			{
				Series:          "Ultimate Spider-Man",
				Number:          "1",
				NumberKind:      "issue",
				Publisher:       "Marvel",
				StartYear:       &year,
				RunVolume:       &volume,
				PublicationYear: &year,
			},
		},
	}

	store, err := characterindex.NewDiscoveryStore(ctx, db)
	must(err)

	service, err := characterindex.New(ctx, db, nil)
	must(err)

	changed, err := store.Sync(ctx, source)
	must(err)

	if !changed {
		t.Fatal("initial discovery not created")
	}

	job, err := store.Load(ctx, "pipeline")
	must(err)

	must(store.SaveResolved(
		ctx, job, []int{73959},
	))

	job, err = store.Load(ctx, "pipeline")
	must(err)

	visible, err := characterDiscoveryVisible(
		ctx, db, "pipeline", 200, 100, job.Fingerprint,
	)

	must(err)

	if visible {
		t.Fatal("unfinished discovery exposed")
	}

	provider := &pipelineCharacterProvider{}

	result, err := service.ImportIssue(
		ctx, provider, "pipeline", 73959, 200, 100,
	)

	must(err)

	if result.Characters != 2 ||
		provider.lists != 1 ||
		provider.details != 2 {
		t.Fatalf("unexpected import: %+v", result)
	}

	must(store.Complete(ctx, job))

	job, err = store.Load(ctx, "pipeline")
	must(err)

	visible, err = characterDiscoveryVisible(
		ctx, db, "pipeline", 200, 100, job.Fingerprint,
	)

	must(err)

	if !visible {
		t.Fatal("completed discovery not published")
	}

	profiles, err := loadBookCharacterProfiles(
		ctx, db, "pipeline",
	)

	must(err)

	if len(profiles) != 2 {
		t.Fatal("published character profiles missing")
	}

	t.Log("Discovery, ingestion and publication connected.")

	var characterID int64

	must(db.QueryRow(`
        SELECT id FROM characters
        WHERE provider='metron'
          AND external_id='145'
    `).Scan(&characterID))

	var encoded bytes.Buffer

	must(jpeg.Encode(
		&encoded,
		image.NewRGBA(image.Rect(0, 0, 32, 48)),
		nil,
	))

	hash := sha256.Sum256(encoded.Bytes())
	digest := hex.EncodeToString(hash[:])
	key := digest + ".jpg"

	directory, err := characterArtworkDirectory(ctx, db)
	must(err)

	must(os.MkdirAll(directory, 0700))

	must(os.WriteFile(
		filepath.Join(directory, key),
		encoded.Bytes(), 0600,
	))

	_, err = db.Exec(`
        UPDATE character_references
        SET status='ready',
            cache_key=?,
            content_sha256=?,
            width=32,
            height=48
        WHERE character_id=?
    `, key, digest, characterID)

	must(err)

	portrait, err := readCharacterPortrait(
		directory, key, digest,
	)

	must(err)

	if !bytes.Equal(portrait, encoded.Bytes()) {
		t.Fatal("cached portrait changed")
	}

	profiles, err = loadBookCharacterProfiles(
		ctx, db, "pipeline",
	)

	must(err)

	found := false

	for _, profile := range profiles {
		if profile.ID == characterID {
			found = profile.HasPortrait
		}
	}

	if !found {
		t.Fatal("portrait availability not published")
	}

	t.Log("Persistent portrait storage and delivery validated.")

	must(database.CreateFirstAdministrator(
		db, "owner", "owner", "fixture",
	))

	token, _, err := auth.NewSession(
		db, "owner", time.Now(),
	)

	must(err)

	t.Setenv("HERMES_PUBLIC_ORIGIN", "https://hermes.test")
	t.Setenv("HERMES_DEV_HTTP", "")

	handler := New(db)
	mux := http.NewServeMux()
	handler.Register(mux)

	request := func(path string, authenticated bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(
			http.MethodGet, path, nil,
		)

		if authenticated {
			r.AddCookie(&http.Cookie{
				Name:  "__Host-hermes",
				Value: token,
			})

			r.Header.Set("X-Hermes-Account", "owner")
		}

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)

		return w
	}

	paths := []string{
		"/api/characters",
		"/api/characters/" + strconv.FormatInt(characterID, 10) + "/books",
		"/api/books/pipeline/characters",
		"/api/books/pipeline/characters/" +
			strconv.FormatInt(characterID, 10) + "/portrait",
	}

	for _, path := range paths {
		if w := request(path, false); w.Code != 401 {
			t.Fatalf(
				"anonymous pipeline access: %s %d",
				path, w.Code,
			)
		}
	}

	w := request("/api/characters", true)

	if w.Code != 200 {
		t.Fatalf(
			"directory HTTP failure: %d %s",
			w.Code, w.Body.String(),
		)
	}

	var response struct {
		Characters []directoryCharacter `json:"characters"`
	}

	must(json.Unmarshal(w.Body.Bytes(), &response))

	// This fixture does not create authoritative ComicInfo
	// metadata. The production source guard must therefore
	// hide its otherwise completed character associations.
	if len(response.Characters) != 0 {
		t.Fatal("unsupported source exposed by directory")
	}

	w = request("/api/books/pipeline/characters", true)

	if w.Code != 200 {
		t.Fatalf("book characters failed: %d", w.Code)
	}

	var bookResponse struct {
		Characters []characterProfile `json:"characters"`
	}

	must(json.Unmarshal(w.Body.Bytes(), &bookResponse))

	if len(bookResponse.Characters) != 0 {
		t.Fatal("unsupported comic identity exposed")
	}

	if w := request(paths[3], true); w.Code != 404 {
		t.Fatal("unsupported source portrait exposed")
	}

	t.Log("HTTP routes reject anonymous and unsupported sources.")

	must(handler.cache.Close())

	fingerprint := job.Fingerprint

	must(db.Close())

	db, err = database.Open(filename)
	must(err)

	store, err = characterindex.NewDiscoveryStore(ctx, db)
	must(err)

	service, err = characterindex.New(ctx, db, nil)
	must(err)

	job, err = store.Load(ctx, "pipeline")
	must(err)

	if job.Status != "completed" ||
		job.Fingerprint != fingerprint {
		t.Fatal("restart lost published discovery")
	}

	restored, err := service.ImportIssue(
		ctx, provider, "pipeline", 73959, 200, 100,
	)

	must(err)

	if !restored.Skipped ||
		provider.lists != 1 ||
		provider.details != 2 {
		t.Fatal("completed issue queried after restart")
	}

	t.Log("Restart persistence and incremental indexing passed.")

	source.References[0].Publisher = "Corrected publisher"

	newFingerprint, err :=
		characterindex.DiscoveryFingerprint(source)

	must(err)

	if newFingerprint == fingerprint {
		t.Fatal("publisher correction ignored")
	}

	changed, err = store.Sync(ctx, source)
	must(err)

	if !changed {
		t.Fatal("changed identity did not invalidate discovery")
	}

	profiles, err = loadBookCharacterProfiles(
		ctx, db, "pipeline",
	)

	must(err)

	if len(profiles) != 0 {
		t.Fatal("obsolete character associations retained")
	}

	visible, err = characterDiscoveryVisible(
		ctx, db, "pipeline", 200, 100, fingerprint,
	)

	must(err)

	if visible {
		t.Fatal("obsolete discovery remained visible")
	}

	t.Log("Publisher corrections invalidate obsolete associations.")
	t.Log("Integrated character pipeline validation passed.")
}
