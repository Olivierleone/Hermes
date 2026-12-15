package database

import (
	"path/filepath"
	"testing"
)

func TestJourneyMigrationRetainsCompletion(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "journey.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO users(id,username,password_hash,role) VALUES ('a','alpha','fixture','reader'),('b','beta','fixture','reader');
 INSERT INTO catalog_comics(identity_hash,series_name,issue_number,match_key,reference_json) VALUES ('issue-one','Synthetic','1','synthetic-1','{"series":"Synthetic","number":"1"}');
 INSERT INTO user_issue_progress(user_id,issue_id,completed) VALUES ('a','issue-one',1);
 DELETE FROM catalog_comics WHERE identity_hash='issue-one';`)
	if err != nil {
		t.Fatal(err)
	}
	if err = migrateJourneys(db); err != nil {
		t.Fatal(err)
	}
	var completed, other int
	if err = db.QueryRow(`SELECT completed FROM user_issue_progress WHERE user_id='a' AND issue_id='issue-one'`).Scan(&completed); err != nil || completed != 1 {
		t.Fatalf("completion lost: %d %v", completed, err)
	}
	if err = db.QueryRow(`SELECT count(*) FROM user_issue_progress WHERE user_id='b'`).Scan(&other); err != nil || other != 0 {
		t.Fatal("account leakage", err)
	}
	_, err = db.Exec(`INSERT INTO catalog_comics(identity_hash,series_name,issue_number,match_key,reference_json) VALUES ('issue-one','Synthetic','1','synthetic-1','{"series":"Synthetic","number":"1"}');`)
	if err != nil {
		t.Fatal(err)
	}
	var identities int
	if err = db.QueryRow(`SELECT count(*) FROM issue_identities WHERE id='issue-one'`).Scan(&identities); err != nil || identities != 1 {
		t.Fatal("identity not stable", err)
	}
}
