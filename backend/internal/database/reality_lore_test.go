package database

import (
	"context"
	"database/sql"
	"testing"
)

func TestRealityLoreMigration(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := migrateRealityLore(db); err != nil {
		t.Fatal(err)
	}

	lore, err := ListRealityLore(
		context.Background(), db, "marvel",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(lore) != 12 {
		t.Fatalf("expected 12 initial entries, got %d", len(lore))
	}

	prime := lore["Earth-616"]
	if prime.Description == "" || prime.SourceURL == "" {
		t.Fatal("missing source-attributed lore")
	}

	_, err = db.Exec(`
UPDATE reality_lore
SET description = 'Reviewed correction'
WHERE franchise = 'marvel'
AND designation = 'Earth-616'
`)
	if err != nil {
		t.Fatal(err)
	}

	if err := migrateRealityLore(db); err != nil {
		t.Fatal(err)
	}

	lore, err = ListRealityLore(
		context.Background(), db, "marvel",
	)
	if err != nil {
		t.Fatal(err)
	}

	if lore["Earth-616"].Description != "Reviewed correction" {
		t.Fatal("migration overwrote an existing correction")
	}

	dc, err := ListRealityLore(
		context.Background(), db, "dc",
	)
	if err != nil || len(dc) != 0 {
		t.Fatal("franchise isolation failed")
	}
}
