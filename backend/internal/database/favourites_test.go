package database

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestAccountFavourites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "favourites.db")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()

	_, err = db.Exec(`
        INSERT INTO users(id,username,password_hash,role)
        VALUES ('a','alpha','fixture','reader'),
               ('b','beta','fixture','reader');

        INSERT INTO books(
            id,title,path,relative_path,format,size,modified,page_count
        )
        VALUES
            ('one','Alpha Comic','/one.cbz','one.cbz','cbz',500,100,20),
            ('two','Beta Comic','/two.cbz','two.cbz','cbz',600,100,30);
    `)
	if err != nil {
		t.Fatal(err)
	}

	set := func(user, book string, value bool) {
		t.Helper()
		if err := SetFavourite(db, user, book, value); err != nil {
			t.Fatal(err)
		}
	}

	check := func(user string, expected ...string) {
		t.Helper()
		ids, err := ListFavouriteIDs(db, user)
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != len(expected) {
			t.Fatalf("account %s: got %v, want %v", user, ids, expected)
		}
		for i := range expected {
			if ids[i] != expected[i] {
				t.Fatalf("account %s: got %v, want %v", user, ids, expected)
			}
		}
	}

	set("a", "one", true)
	set("a", "one", true)
	set("b", "two", true)

	check("a", "one")
	check("b", "two")

	result, err := ListBooksForUser(
		"a", db, "", "", 48, 0, "favourites",
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 1 || len(result.Books) != 1 ||
		result.Books[0].ID != "one" {
		t.Fatalf("incorrect favourites page: %+v", result)
	}

	result, err = ListBooksForUser(
		"a", db, "Beta", "", 48, 0, "favourites",
	)
	if err != nil || result.Total != 0 {
		t.Fatalf("favourites search failed: %+v %v", result, err)
	}

	set("a", "two", false)
	check("b", "two")

	if err := SetFavourite(db, "", "one", true); !errors.Is(err, ErrFavouriteAccount) {
		t.Fatalf("anonymous favourite accepted: %v", err)
	}

	if err := SetFavourite(db, "a", "missing", true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing book accepted: %v", err)
	}

	if _, err := db.Exec(
		"UPDATE books SET available=0 WHERE id='one'",
	); err != nil {
		t.Fatal(err)
	}

	check("a")

	if _, err := db.Exec(
		"UPDATE books SET available=1 WHERE id='one'",
	); err != nil {
		t.Fatal(err)
	}

	check("a", "one")

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}

	check("a", "one")
	check("b", "two")

	set("a", "one", false)
	set("a", "one", false)

	check("a")
	check("b", "two")

	if _, err := db.Exec(
		"DELETE FROM users WHERE id='b'",
	); err != nil {
		t.Fatal(err)
	}

	check("b")
}
