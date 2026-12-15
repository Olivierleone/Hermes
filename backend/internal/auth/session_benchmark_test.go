package auth

import (
	"hermes/internal/database"
	"path/filepath"
	"testing"
	"time"
)

func BenchmarkSessionLookup(b *testing.B) {
	db, err := database.Open(filepath.Join(b.TempDir(), "fixture.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	if err := database.CreateFirstAdministrator(db, "owner", "owner", "fixture"); err != nil {
		b.Fatal(err)
	}
	now := time.Now()
	token, _, err := NewSession(db, "owner", now)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := LookupSession(db, token, now); err != nil {
			b.Fatal(err)
		}
	}
}
