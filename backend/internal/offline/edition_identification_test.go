package offline

import (
	"context"
	"database/sql"
	"hermes/internal/database"
	"path/filepath"
	"testing"
)

func TestEditionIdentityIndependentOfReprintCoverage(t *testing.T) {
	local, err := database.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	_, err = local.Exec(`INSERT INTO books(id,title,path,relative_path,format,size,modified,page_count,library_id) VALUES('book','Fixture','fixture.cbz','fixture.cbz','cbz',10,1,1,'default')`)
	if err != nil {
		t.Fatal(err)
	}
	year := 2020
	if err = database.SaveBookMetadata(local, database.BookMetadata{BookID: "book", Series: "Synthetic Collected", Number: "1", Publisher: "Fixture Press", Year: &year, Source: database.MetadataSourceComicInfo, SourceModified: 1, SourceSize: 10}); err != nil {
		t.Fatal(err)
	}
	catalog, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer catalog.Close()
	// Deliberately no reprints/stories tables: identity must not depend on coverage.
	_, err = catalog.Exec(`CREATE TABLE publishers(id INTEGER PRIMARY KEY,name TEXT);CREATE TABLE series(id INTEGER PRIMARY KEY,name TEXT,publisher_id INTEGER,publishing_format TEXT,year_began INTEGER);CREATE TABLE issues(id INTEGER PRIMARY KEY,series_id INTEGER,number TEXT,title TEXT,key_date TEXT,valid_isbn TEXT,variant_of_id INTEGER,sort_code INTEGER);INSERT INTO publishers VALUES(1,'Fixture Press');INSERT INTO series VALUES(1,'Synthetic Collected',1,'collected edition',2020);INSERT INTO issues VALUES(71,1,'1','','2020-01-01','',NULL,1)`)
	if err != nil {
		t.Fatal(err)
	}
	provider := &Provider{db: catalog}
	result, err := provider.IdentifyCollectedEdition(context.Background(), local, "book")
	if err != nil || result.Status != "matched" || result.EditionID != 71 {
		t.Fatal("identity incorrectly depends on links", result, err)
	}
	var count int
	if err = local.QueryRow(`SELECT count(*) FROM collected_edition_issues`).Scan(&count); err != nil || count != 0 {
		t.Fatal("identity lookup changed associations", err)
	}
}
