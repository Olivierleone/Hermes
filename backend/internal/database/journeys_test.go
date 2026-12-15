package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestJourneyRefreshAndAccountIsolation(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "journeys.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	_, err = db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES('a','alpha','fixture','reader'),('b','beta','fixture','reader');
 INSERT INTO catalog_sources(id,name,reference) VALUES('source','Synthetic order','fixture');
 INSERT INTO catalog_reading_lists(id,source_id,source_path,name,entry_count) VALUES(1,'source','fixture.cbl','Synthetic',2);
 INSERT INTO catalog_comics(id,identity_hash,series_name,issue_number,match_key,reference_json) VALUES(1,'one','Synthetic','1','one','{"series":"Synthetic","number":"1"}'),(2,'annual','Synthetic','1','annual','{"series":"Synthetic","number":"1","numberKind":"annual"}');
 INSERT INTO catalog_reading_entries(list_id,position,comic_id) VALUES(1,1,1),(1,2,2);`)
	if err != nil {
		t.Fatal(err)
	}
	id, err := StartCatalogJourney(ctx, db, "a", 1)
	if err != nil {
		t.Fatal(err)
	}
	j, err := GetJourney(ctx, db, "a", id, 0, 48)
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Steps) != 2 || j.Steps[0].Status != "missing" {
		t.Fatalf("unexpected journey %+v", j)
	}
	first := j.Steps[0].ID
	if position, e := JourneyPosition(ctx, db, "a", id, "", "resume"); e != nil || position != 1 {
		t.Fatal("resume skipped missing issue", e)
	}
	if err = SetJourneyState(ctx, db, "a", id, first, "complete", ""); err != nil {
		t.Fatal(err)
	}
	if position, e := JourneyPosition(ctx, db, "a", id, "", "resume"); e != nil || position != 2 {
		t.Fatal("resume did not advance after completion", e)
	}
	if err = SetJourneyState(ctx, db, "b", id, first, "complete", ""); err == nil {
		t.Fatal("cross-account write accepted")
	}
	if _, err = GetJourney(ctx, db, "b", id, 0, 48); err == nil {
		t.Fatal("cross-account read accepted")
	}
	_, err = db.Exec(`DELETE FROM catalog_reading_lists WHERE id=1; DELETE FROM catalog_comics; INSERT INTO catalog_reading_lists(id,source_id,source_path,name,entry_count) VALUES(7,'source','fixture.cbl','Updated',2); INSERT INTO catalog_comics(id,identity_hash,series_name,issue_number,match_key,reference_json) VALUES(11,'one','Synthetic','1','one','{"series":"Synthetic","number":"1"}'),(12,'annual','Synthetic','1','annual','{"series":"Synthetic","number":"1","numberKind":"annual"}'); INSERT INTO catalog_reading_entries(list_id,position,comic_id) VALUES(7,2,11),(7,1,12);`)
	if err != nil {
		t.Fatal(err)
	}
	refreshed, err := StartCatalogJourney(ctx, db, "a", 7)
	if err != nil || refreshed != id {
		t.Fatal("journey identity changed", err)
	}
	j, err = GetJourney(ctx, db, "a", id, 0, 48)
	if err != nil {
		t.Fatal(err)
	}
	if j.Steps[1].ID != first || !j.Steps[1].Completed || j.Steps[0].Completed {
		t.Fatal("refresh lost or conflated issue completion")
	}
	if _, err = StartCatalogJourney(ctx, db, "b", 7); err != nil {
		t.Fatal(err)
	}
	j, err = GetJourney(ctx, db, "b", id, 0, 48)
	if err != nil || j.Completed != 0 {
		t.Fatal("new reader inherited completion", err)
	}
}
