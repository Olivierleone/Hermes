package database

import (
	"path/filepath"
	"testing"
)

func TestCharacterIdentitySchemaWithoutWorker(t *testing.T) {
	filename := filepath.Join(
		t.TempDir(), "identity-schema.sqlite",
	)

	db, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()

	verify := func() {
		t.Helper()

		for _, name := range []string{
			"character_discovery_identities",
			"idx_character_discovery_gcd",
		} {
			var count int

			err := db.QueryRow(`
                SELECT COUNT(*)
                FROM sqlite_master
                WHERE name=?
            `, name).Scan(&count)

			if err != nil || count != 1 {
				t.Fatalf(
					"missing schema %s: %d %v",
					name, count, err,
				)
			}
		}
	}

	verify()

	// Simulate an older database without the bridge.
	if _, err := db.Exec(`
        DROP TABLE character_discovery_identities
    `); err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	db = reopened

	// Startup must restore the missing schema
	// without initializing the background worker.
	verify()
}
