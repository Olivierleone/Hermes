package database

import (
	"errors"
	"sync"
	"testing"
)

func TestAccountMigrationPreservesLegacyAndClaimsOnce(t *testing.T) {
	db := newProgressTestDB(t)
	if err := SaveProgress(db, "book1", 42, true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := MigrateAccounts(db); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []string{"first", "second"} {
		wg.Add(1)
		go func(id string) { defer wg.Done(); results <- CreateFirstAdministrator(db, id, id, "fixture-hash") }(id)
	}
	wg.Wait()
	close(results)
	success, claimed := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, ErrSetupComplete) {
			claimed++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || claimed != 1 {
		t.Fatalf("success=%d rejected=%d", success, claimed)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM user_reading_progress u JOIN reading_progress p ON p.book_id=u.book_id WHERE u.current_page=p.current_page AND u.completed=p.completed AND u.updated_at=p.updated_at`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("copy count=%d error=%v", count, err)
	}
	if _, err := db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES('reader','reader','fixture','reader')`); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM user_reading_progress WHERE user_id='reader'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("new account count=%d error=%v", count, err)
	}
	if _, err := db.Exec(`DELETE FROM users`); err != nil {
		t.Fatal(err)
	}
	if err := CreateFirstAdministrator(db, "third", "third", "fixture"); !errors.Is(err, ErrSetupComplete) {
		t.Fatalf("setup reopened: %v", err)
	}
	legacy, err := GetProgress(db, "book1")
	if err != nil || legacy.CurrentPage != 42 || !legacy.Completed {
		t.Fatalf("legacy changed: %+v %v", legacy, err)
	}
}

func TestSetupRollbackLeavesProgressUntouched(t *testing.T) {
	db := newProgressTestDB(t)
	if err := MigrateAccounts(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES('existing','taken','fixture','reader')`); err != nil {
		t.Fatal(err)
	}
	if err := CreateFirstAdministrator(db, "admin", "taken", "fixture"); err == nil {
		t.Fatal("expected unique username rejection")
	}
	if err := CreateFirstAdministrator(db, "admin", "owner", "fixture"); err != nil {
		t.Fatal(err)
	}
	var check string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		t.Fatalf("integrity %s %v", check, err)
	}
}
