package auth

import (
	"strings"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	a, err := HashPassword("synthetic password")
	if err != nil {
		t.Fatal(err)
	}
	b, err := HashPassword("synthetic password")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("salts reused")
	}
	for _, tc := range []struct {
		hash, password string
		want           bool
	}{
		{a, "synthetic password", true}, {a, "incorrect password", false},
		{strings.Replace(a, "m=19456", "m=999999999", 1), "synthetic password", false},
		{"invalid", "synthetic password", false}, {a, strings.Repeat("x", 1025), false},
	} {
		got, err := VerifyPassword(tc.hash, tc.password)
		if err != nil || got != tc.want {
			t.Fatalf("verification got %v error %v", got, err)
		}
	}
	for _, p := range []string{"short", strings.Repeat("x", 1025)} {
		if _, err := HashPassword(p); err != ErrPassword {
			t.Fatalf("password bounds: %v", err)
		}
	}
}

func TestHashConcurrencyBound(t *testing.T) {
	hashSlot <- struct{}{}
	defer func() { <-hashSlot }()
	if _, err := HashPassword("synthetic password"); err != ErrBusy {
		t.Fatalf("expected busy, got %v", err)
	}
}
