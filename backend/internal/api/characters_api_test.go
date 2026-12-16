package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

func TestBookCharacterProfiles(t *testing.T) {
	db, err := database.Open(filepath.Join(
		t.TempDir(), "characters.sqlite",
	))

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	_, err = db.Exec(`
        INSERT INTO books (
            id,title,path,relative_path,
            format,size,modified,page_count
        ) VALUES
        ('a','Comic A','a.cbz','a.cbz',
         'cbz',100,200,45),
        ('b','Comic B','b.cbz','b.cbz',
         'cbz',100,200,45)
    `)

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	spider := database.CharacterImport{
		ExternalID: 145,
		Name:       "Spider-Man",
	}

	aunt := database.CharacterImport{
		ExternalID: 595,
		Name:       "Aunt May",
	}

	for _, id := range []int{73959, 73960} {
		if _, err := database.SaveMetronIssueCharacters(
			ctx, db, "a", id, 200, 100,
			[]database.CharacterImport{spider},
		); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := database.SaveMetronIssueCharacters(
		ctx, db, "b", 73961, 200, 100,
		[]database.CharacterImport{aunt},
	); err != nil {
		t.Fatal(err)
	}

	profiles, err := loadBookCharacterProfiles(
		ctx, db, "a",
	)

	if err != nil ||
		len(profiles) != 1 ||
		profiles[0].Name != "Spider-Man" ||
		len(profiles[0].IssueIDs) != 2 ||
		profiles[0].HasPortrait {
		t.Fatalf(
			"unexpected profiles: %+v %v",
			profiles, err,
		)
	}

	_, err = db.Exec(`
        UPDATE books
        SET modified=201
        WHERE id='a'
    `)

	if err != nil {
		t.Fatal(err)
	}

	profiles, err = loadBookCharacterProfiles(
		ctx, db, "a",
	)

	if err != nil || len(profiles) != 0 {
		t.Fatal("stale character appearances exposed")
	}

	profiles, err = loadBookCharacterProfiles(
		ctx, db, "b",
	)

	if err != nil ||
		len(profiles) != 1 ||
		profiles[0].Name != "Aunt May" {
		t.Fatal("unrelated character associations damaged")
	}

	t.Log("Character deduplication and issue aggregation passed.")
	t.Log("Book isolation and stale archive filtering passed.")
}

func TestCharacterPortraitIntegrity(t *testing.T) {
	directory := t.TempDir()

	var encoded bytes.Buffer

	img := image.NewRGBA(
		image.Rect(0, 0, 32, 48),
	)

	if err := jpeg.Encode(
		&encoded, img, nil,
	); err != nil {
		t.Fatal(err)
	}

	hash := sha256.Sum256(encoded.Bytes())
	digest := hex.EncodeToString(hash[:])
	key := digest + ".jpg"

	path := filepath.Join(directory, key)

	if err := os.WriteFile(
		path, encoded.Bytes(), 0600,
	); err != nil {
		t.Fatal(err)
	}

	data, err := readCharacterPortrait(
		directory, key, digest,
	)

	if err != nil ||
		!bytes.Equal(data, encoded.Bytes()) {
		t.Fatal("valid portrait rejected")
	}

	if _, err := readCharacterPortrait(
		directory, "../outside.jpg", digest,
	); err == nil {
		t.Fatal("path traversal accepted")
	}

	if err := os.WriteFile(
		path, []byte("corrupted"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := readCharacterPortrait(
		directory, key, digest,
	); err == nil {
		t.Fatal("corrupted portrait delivered")
	}

	t.Log("Portrait integrity and path validation passed.")
}

func TestCharacterRoutesRegistered(t *testing.T) {
	db, err := database.Open(filepath.Join(
		t.TempDir(), "routes.sqlite",
	))

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	handler := New(db)
	mux := http.NewServeMux()

	handler.registerPrivate(mux)

	routes := map[string]string{
		"/api/books/a/characters": "GET /api/books/{id}/characters",

		"/api/books/a/characters/1/portrait": "GET /api/books/{id}/characters/{characterID}/portrait",
	}

	for path, expected := range routes {
		request := httptest.NewRequest(
			http.MethodGet, path, nil,
		)

		_, pattern := mux.Handler(request)

		if pattern != expected {
			t.Fatalf(
				"route mismatch: %s %s",
				path, pattern,
			)
		}
	}

	t.Log("Character routes registered in private API.")
}
