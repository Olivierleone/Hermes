package database

import (
	"path/filepath"
	"testing"
)

// Compare identical 500-book synthetic listings with warm SQLite/OS caches.
func BenchmarkAccountProgressListing(b *testing.B) {
	db, err := Open(filepath.Join(b.TempDir(), "fixture.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<500)
 INSERT INTO books(id,title,path,relative_path,format,size,modified,page_count) SELECT CAST(x AS TEXT),'Synthetic '||x,'/synthetic/'||x,x||'.cbz','cbz',100,1,100 FROM n;
 INSERT INTO reading_progress(book_id,current_page,completed) SELECT id,5,0 FROM books;`)
	if err != nil {
		b.Fatal(err)
	}
	if err := CreateFirstAdministrator(db, "owner", "owner", "fixture"); err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct{ name, owner string }{{"legacy", ""}, {"account", "owner"}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := ListBooksForUser(tc.owner, db, "", "", 48, 0, "reading"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
