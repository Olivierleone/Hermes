package offline

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestTypedReprintEvidence(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "metadata.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE issues(id INTEGER PRIMARY KEY,variant_of_id INTEGER);CREATE TABLE stories(id INTEGER PRIMARY KEY,issue_id INTEGER,type_id INTEGER);CREATE TABLE story_types(id INTEGER PRIMARY KEY,name TEXT);CREATE TABLE reprints(id INTEGER PRIMARY KEY,origin_issue_id INTEGER,origin_id INTEGER,target_issue_id INTEGER,target_id INTEGER,notes TEXT); INSERT INTO issues VALUES(1,NULL),(2,NULL),(3,1),(10,NULL); INSERT INTO story_types VALUES(1,'cover'),(19,'comic story');INSERT INTO stories VALUES(101,1,19),(102,2,1),(103,3,19),(201,10,19),(202,10,1); INSERT INTO reprints VALUES(1,1,NULL,10,NULL,''),(2,NULL,101,10,NULL,'partial story'),(3,NULL,102,NULL,202,''),(4,NULL,103,NULL,201,'');`)
	if err != nil {
		t.Fatal(err)
	}
	p := &Provider{db: db}
	evidence, err := p.ListReprintEvidence(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(evidence) != 4 {
		t.Fatal("missing mixed issue/story links", evidence)
	}
	expected := []string{"issue", "unspecified", "cover_only", "story"}
	for i, e := range evidence {
		if e.Kind != expected[i] {
			t.Fatal("evidence misclassified", e)
		}
	}
	if evidence[1].OriginIssueID != 1 || evidence[3].VariantOfID == nil {
		t.Fatal("lost origin story or variant evidence")
	}
}
