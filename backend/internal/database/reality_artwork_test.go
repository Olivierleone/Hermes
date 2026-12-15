package database

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRealityArtworkPermanent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "artwork.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if err := migrateRealityLore(db); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	names := []string{
		"Earth-616",
		"Earth-1610",
		"Earth-65",
		"Earth-928",
	}

	first, err := EnsureRealityArtwork(
		ctx, db, "marvel", names,
	)
	if err != nil {
		t.Fatal(err)
	}

	if first["earth-616"] != "earth-prime.webp" {
		t.Fatal("prime Earth has incorrect artwork")
	}

	seen := make(map[string]bool)

	for _, name := range names {
		art := first[realityArtworkIdentity(name)]

		if art == "" || seen[art] {
			t.Fatal("missing or duplicate initial artwork")
		}

		seen[art] = true
	}

	second, err := EnsureRealityArtwork(
		ctx, db, "marvel",
		[]string{
			"Earth-65",
			"Earth-616",
			"Earth-9997",
			"EARTH-1610",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	for name, art := range first {
		if second[name] != art {
			t.Fatalf("artwork changed for %s", name)
		}
	}

	if second["earth-9997"] == "" {
		t.Fatal("new reality not assigned")
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	reopened.SetMaxOpenConns(1)

	third, err := EnsureRealityArtwork(
		ctx, reopened, "marvel", names,
	)
	if err != nil {
		t.Fatal(err)
	}

	for name, art := range first {
		if third[name] != art {
			t.Fatalf("restart changed %s", name)
		}
	}
}

func TestRealityArtworkCapacity(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if err := migrateRealityLore(db); err != nil {
		t.Fatal(err)
	}

	names := []string{"Earth-616"}

	for i := 0; i < 100; i++ {
		names = append(names, fmt.Sprintf("Test-%d", i))
	}

	result, err := EnsureRealityArtwork(
		context.Background(), db, "marvel", names,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 101 {
		t.Fatalf("expected 101 assignments, got %d", len(result))
	}

	for _, name := range names[1:] {
		if result[realityArtworkIdentity(name)] ==
			"earth-prime.webp" {
			t.Fatal("reserved prime Earth artwork reused")
		}
	}
}

func TestRealityArtworkFranchiseIsolation(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if err := migrateRealityLore(db); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	marvel, err := EnsureRealityArtwork(
		ctx, db, "marvel", []string{"Earth-616"},
	)
	if err != nil {
		t.Fatal(err)
	}

	dc, err := EnsureRealityArtwork(
		ctx, db, "dc", []string{"Earth-616"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if marvel["earth-616"] == dc["earth-616"] {
		t.Fatal("reserved Marvel artwork leaked")
	}
}
