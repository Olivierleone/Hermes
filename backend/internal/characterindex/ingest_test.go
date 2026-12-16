package characterindex

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

type fixtureProvider struct {
	lists   int
	details int
	fail    bool
	empty   bool
}

func (p *fixtureProvider) ListIssueCharacters(
	_ context.Context,
	_ int,
) ([]omnibus.MetronCharacterReference, error) {
	p.lists++

	if p.empty {
		return nil, nil
	}

	return []omnibus.MetronCharacterReference{
		{ID: 145, Name: "Spider-Man"},
		{ID: 595, Name: "Aunt May"},
	}, nil
}

func (p *fixtureProvider) GetCharacterDetails(
	_ context.Context,
	id int,
) (omnibus.MetronCharacterDetails, error) {
	p.details++

	if p.fail {
		return omnibus.MetronCharacterDetails{},
			errors.New("temporary provider failure")
	}

	return omnibus.MetronCharacterDetails{
		ID:    id,
		Name:  "Fixture",
		Image: "https://static.metron.cloud/fixture.jpg",
	}, nil
}

func TestCharacterIngestion(t *testing.T) {
	ctx := context.Background()

	filename := filepath.Join(
		t.TempDir(), "index.sqlite",
	)

	db, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	_, err = db.Exec(`
        INSERT INTO books (
            id,title,path,relative_path,
            format,size,modified,page_count
        ) VALUES
        ('a','Comic A','a.cbz','a.cbz',
         'cbz',100,200,45),
        ('b','Comic B','b.cbz','b.cbz',
         'cbz',100,200,45)
    `)

	if err != nil {
		t.Fatal(err)
	}

	busy := true

	service, err := New(
		ctx, db, func() bool { return busy },
	)

	if err != nil {
		t.Fatal(err)
	}

	provider := &fixtureProvider{}

	_, err = service.ImportIssue(
		ctx, provider, "a", 73959, 200, 100,
	)

	if !errors.Is(err, ErrReaderActive) ||
		provider.lists != 0 {
		t.Fatal("reader protection failed")
	}

	busy = false
	provider.fail = true

	_, err = service.ImportIssue(
		ctx, provider, "a", 73959, 200, 100,
	)

	if err == nil {
		t.Fatal("provider failure ignored")
	}

	var completed int

	err = db.QueryRow(`
        SELECT COUNT(*)
        FROM character_index_completed
    `).Scan(&completed)

	if err != nil || completed != 0 {
		t.Fatal("failed import marked complete")
	}

	provider.fail = false

	first, err := service.ImportIssue(
		ctx, provider, "a", 73959, 200, 100,
	)

	if err != nil ||
		first.Characters != 2 ||
		first.References != 2 ||
		first.DetailRequests != 2 {
		t.Fatalf("first import: %+v %v", first, err)
	}

	lists, details := provider.lists, provider.details

	again, err := service.ImportIssue(
		ctx, provider, "a", 73959, 200, 100,
	)

	if err != nil ||
		!again.Skipped ||
		provider.lists != lists ||
		provider.details != details {
		t.Fatal("unchanged issue was queried again")
	}

	// New issue, existing character identities.
	next, err := service.ImportIssue(
		ctx, provider, "b", 73960, 200, 100,
	)

	if err != nil ||
		next.Characters != 2 ||
		next.References != 0 ||
		next.DetailRequests != 0 ||
		provider.details != details {
		t.Fatalf("character cache reuse: %+v %v", next, err)
	}

	provider.empty = true

	empty, err := service.ImportIssue(
		ctx, provider, "b", 73961, 200, 100,
	)

	if err != nil || empty.Characters != 0 {
		t.Fatal("empty issue metadata import failed")
	}

	lists = provider.lists

	empty, err = service.ImportIssue(
		ctx, provider, "b", 73961, 200, 100,
	)

	if err != nil ||
		!empty.Skipped ||
		provider.lists != lists {
		t.Fatal("empty issue was queried again")
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := database.Open(filename)

	if err != nil {
		t.Fatal(err)
	}

	defer reopened.Close()

	service, err = New(ctx, reopened, nil)

	if err != nil {
		t.Fatal(err)
	}

	lists = provider.lists

	restored, err := service.ImportIssue(
		ctx, provider, "a", 73959, 200, 100,
	)

	if err != nil ||
		!restored.Skipped ||
		provider.lists != lists {
		t.Fatal("restart lost completed index")
	}

	_, err = reopened.Exec(`
        UPDATE books
        SET modified=201
        WHERE id='a'
    `)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := service.ImportIssue(
		ctx, provider, "a", 73959, 200, 100,
	); err == nil {
		t.Fatal("stale archive import accepted")
	}

	provider.empty = false

	changed, err := service.ImportIssue(
		ctx, provider, "a", 73959, 201, 100,
	)

	if err != nil ||
		changed.Skipped ||
		changed.Characters != 2 ||
		changed.DetailRequests != 0 {
		t.Fatalf("changed archive: %+v %v", changed, err)
	}

	t.Log("Reader priority passed.")
	t.Log("Provider failure recovery passed.")
	t.Log("Cross-issue character metadata reuse passed.")
	t.Log("Empty issue completion passed.")
	t.Log("Restart persistence and incremental indexing passed.")
}
