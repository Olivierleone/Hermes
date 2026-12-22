package api

import (
	"context"
	"path/filepath"
	"testing"

	"hermes/internal/characterindex"
	"hermes/internal/database"
)

func TestExactRealityIssueCharacters(t *testing.T) {
	ctx := context.Background()

	db, err := database.Open(
		filepath.Join(t.TempDir(), "reality-characters.sqlite"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}

	exec(`
        INSERT INTO books (
            id,title,path,relative_path,
            format,size,modified,page_count
        )
        VALUES
            ('atlas-a','Collection A','a.cbz',
             'a.cbz','cbz',100,200,100),
            ('atlas-b','Collection B','b.cbz',
             'b.cbz','cbz',100,200,100)
    `)

	for _, bookID := range []string{"atlas-a", "atlas-b"} {
		exec(`
            INSERT INTO character_discovery_jobs (
                book_id,source_modified,source_size,
                fingerprint,resolver_version,
                status,issue_ids_json
            )
            VALUES (?,200,100,'fixture',?,
                    'resolved','[501,502,503]')
        `, bookID, characterindex.DiscoveryVersion)

		for i := 0; i < 3; i++ {
			gcd := []string{"101", "102", "103"}[i]
			metron := 501 + i

			exec(`
                INSERT INTO character_discovery_identities (
                    book_id,fingerprint,gcd_id,metron_id
                )
                VALUES (?,'fixture',?,?)
            `, bookID, gcd, metron)

			exec(`
                INSERT INTO character_index_completed (
                    book_id,issue_id,source_modified,
                    source_size,index_version
                )
                VALUES (?,?,200,100,?)
            `, bookID, metron, characterindex.IndexVersion)
		}
	}

	exec(`
        INSERT INTO characters (
            id,provider,external_id,name
        )
        VALUES
            (1,'metron','11','Character A'),
            (2,'metron','22','Character B'),
            (3,'metron','33','Shared Character'),
            (4,'metron','44','Other Archive Character'),
            (5,'metron','55','Stale Character')
    `)

	exec(`
        INSERT INTO character_issue_appearances (
            character_id,book_id,source,
            external_issue_id,source_modified,source_size
        )
        VALUES
            (1,'atlas-a','metron','501',200,100),
            (2,'atlas-a','metron','502',200,100),
            (3,'atlas-a','metron','501',200,100),
            (3,'atlas-a','metron','502',200,100),
            (4,'atlas-b','metron','501',200,100),
            (5,'atlas-a','metron','501',199,100)
    `)

	exec(`
        INSERT INTO character_references (
            character_id,source,source_url,
            cache_key,content_sha256,status,verification
        )
        VALUES
            (1,'metron','fixture-a','a.jpg',
             'fixture-hash','ready','unverified'),
            (2,'metron','fixture-b','b.jpg',
             'fixture-hash','ready','rejected'),
            (3,'other','fixture-c','c.jpg',
             'fixture-hash','ready','verified')
    `)

	load := func(
		bookID, fingerprint string, gcdID int64,
	) ([]directoryCharacter, bool) {
		t.Helper()

		result, indexed, err := loadRealityIssueCharacters(
			ctx, db, bookID, fingerprint, gcdID,
		)

		if err != nil {
			t.Fatal(err)
		}

		return result, indexed
	}

	t.Run("exact issue isolation", func(t *testing.T) {
		result, indexed := load("atlas-a", "fixture", 101)

		if !indexed || len(result) != 2 ||
			result[0].ID != 1 || result[1].ID != 3 {
			t.Fatalf("incorrect issue characters: %+v", result)
		}

		if !result[0].HasPortrait || result[1].HasPortrait {
			t.Fatal("incorrect portrait availability")
		}

		if result[0].PortraitBookID != "atlas-a" {
			t.Fatal("incorrect portrait archive")
		}
	})

	t.Run("second issue same omnibus", func(t *testing.T) {
		result, indexed := load("atlas-a", "fixture", 102)

		if !indexed || len(result) != 2 ||
			result[0].ID != 2 || result[1].ID != 3 {
			t.Fatalf("incorrect second issue: %+v", result)
		}

		if result[0].HasPortrait {
			t.Fatal("rejected portrait exposed")
		}
	})

	t.Run("archive isolation", func(t *testing.T) {
		result, indexed := load("atlas-b", "fixture", 101)

		if !indexed || len(result) != 1 ||
			result[0].ID != 4 {
			t.Fatal("characters leaked between archives")
		}
	})

	t.Run("indexed empty issue", func(t *testing.T) {
		result, indexed := load("atlas-a", "fixture", 103)

		if !indexed || len(result) != 0 {
			t.Fatal("empty indexed issue mishandled")
		}
	})

	t.Run("unknown catalog issue", func(t *testing.T) {
		result, indexed := load("atlas-a", "fixture", 999)

		if indexed || len(result) != 0 {
			t.Fatal("unknown catalog issue accepted")
		}
	})

	t.Run("stale fingerprint", func(t *testing.T) {
		result, indexed := load("atlas-a", "obsolete", 101)

		if indexed || len(result) != 0 {
			t.Fatal("stale fingerprint accepted")
		}
	})

	t.Run("incomplete issue hidden", func(t *testing.T) {
		exec(`
            DELETE FROM character_index_completed
            WHERE book_id='atlas-a' AND issue_id=501
        `)

		result, indexed := load("atlas-a", "fixture", 101)

		if indexed || len(result) != 0 {
			t.Fatal("incomplete issue exposed")
		}
	})

	t.Run("stale archive hidden", func(t *testing.T) {
		exec(`
            UPDATE books SET modified=201
            WHERE id='atlas-a'
        `)

		result, indexed := load("atlas-a", "fixture", 102)

		if indexed || len(result) != 0 {
			t.Fatal("obsolete archive exposed")
		}
	})

	t.Run("pending discovery hidden", func(t *testing.T) {
		exec(`
            UPDATE character_discovery_jobs
            SET status='pending'
            WHERE book_id='atlas-b'
        `)

		result, indexed := load("atlas-b", "fixture", 101)

		if indexed || len(result) != 0 {
			t.Fatal("pending discovery exposed")
		}
	})
}
