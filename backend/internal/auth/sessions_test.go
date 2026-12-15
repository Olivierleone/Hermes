package auth

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/database"
)

func TestSessionLifecycle(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "fixture.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.MigrateAccounts(db); err != nil {
		t.Fatal(err)
	}
	if err := database.CreateFirstAdministrator(db, "owner", "owner", "fixture-hash"); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	token, csrf, err := NewSession(db, "owner", now)
	if err != nil {
		t.Fatal(err)
	}
	who, err := LookupSession(db, token, now)
	if err != nil || who.ID != "owner" || who.Role != "admin" {
		t.Fatalf("identity %+v %v", who, err)
	}
	if !CheckCSRF(db, token, csrf) || CheckCSRF(db, token, token) {
		t.Fatal("CSRF validation")
	}
	var stored []byte
	if err := db.QueryRow(`SELECT token_digest FROM sessions`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if string(stored) == token || len(stored) != 32 {
		t.Fatal("raw token persisted")
	}
	if _, err := LookupSession(db, token, now.Add(IdleLifetime)); !errors.Is(err, ErrSession) {
		t.Fatalf("idle expiry: %v", err)
	}
	if _, err := LookupSession(db, token, now.Add(AbsoluteLifetime)); !errors.Is(err, ErrSession) {
		t.Fatalf("absolute expiry: %v", err)
	}
	if err := RevokeSession(db, token); err != nil {
		t.Fatal(err)
	}
	if _, err := LookupSession(db, token, now); !errors.Is(err, ErrSession) {
		t.Fatalf("logout: %v", err)
	}
	token, _, err = NewSession(db, "owner", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := ChangePassword(db, "owner", "replacement-fixture"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := NewSessionForPassword(db, "owner", "fixture-hash", now); !errors.Is(err, ErrSession) {
		t.Fatal("login issued a session after a concurrent password reset")
	}
	if err := ChangeVerifiedPassword(db, "owner", "fixture-hash", "stale-update"); !errors.Is(err, ErrSession) {
		t.Fatal("stale password update accepted")
	}
	if _, err := LookupSession(db, token, now); !errors.Is(err, ErrSession) {
		t.Fatalf("password revocation: %v", err)
	}
	token, _, err = NewSession(db, "owner", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET disabled=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := LookupSession(db, token, now); !errors.Is(err, ErrSession) {
		t.Fatalf("disabled user: %v", err)
	}
	if _, _, err := NewSession(db, "owner", now); !errors.Is(err, ErrSession) {
		t.Fatalf("disabled issuance: %v", err)
	}
}
