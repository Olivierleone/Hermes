package api

import (
	"context"
	"encoding/json"
	"testing"

	"hermes/internal/characterindex"
	"hermes/internal/database"
	"hermes/internal/omnibus"
)

func TestRealityCharactersHTTPCollected(t *testing.T) {
	a, mux, tokens := statisticsHTTPFixture(t)
	ctx := context.Background()

	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := a.db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}

	// Attach explicit catalog identity to the existing
	// collected issue fixture.
	exec(`
        UPDATE collected_edition_issues
        SET reference_json=json_set(
            reference_json,
            '$.gcdId','100',
            '$.numberKind','issue'
        )
        WHERE book_id='atlas-collection'
          AND position=1
    `)

	exec(`
        INSERT INTO collected_edition_issues (
            book_id,position,match_key,reference_json
        )
        VALUES (
            'atlas-collection',2,'fixture-issue-2',
            '{"gcdId":"102","series":"The X-Men","number":"2","numberKind":"issue","publisher":"Marvel Comics","startYear":1963,"publicationYear":1963}'
        )
    `)

	book, err := database.GetBook(
		a.db, "atlas-collection",
	)
	if err != nil {
		t.Fatal(err)
	}

	source, supported, err :=
		a.characterDiscoverySource(ctx, book)

	if err != nil || !supported {
		t.Fatalf(
			"unsupported collection fixture: %v",
			err,
		)
	}

	store, err := characterindex.NewDiscoveryStore(
		ctx, a.db,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.Sync(ctx, source); err != nil {
		t.Fatal(err)
	}

	job, err := store.Load(ctx, book.ID)
	if err != nil {
		t.Fatal(err)
	}

	resolved := []omnibus.MetronSeriesReference{
		{
			GCDID:    "100",
			MetronID: 501,
			SeriesID: 50,
			Source:   "metron",
		},
	}

	resolved = append(resolved, omnibus.MetronSeriesReference{
		GCDID:    "102",
		MetronID: 502,
		SeriesID: 50,
		Source:   "metron",
	})

	if err := store.SaveResolvedIdentities(
		ctx, job, source, resolved,
	); err != nil {
		t.Fatal(err)
	}

	exec(`
        INSERT INTO characters (
            id,provider,external_id,name
        )
        VALUES
            (9001,'metron','9001','Atlas Character'),
            (9002,'metron','9002','Unrelated Character')
    `)

	exec(`
        INSERT INTO character_issue_appearances (
            character_id,book_id,source,
            external_issue_id,source_modified,source_size
        )
        VALUES
            (9001,?,'metron','501',?,?),
            (9002,?,'metron','502',?,?)
    `,
		book.ID, book.Modified, book.Size,
		book.ID, book.Modified, book.Size,
	)

	exec(`
        INSERT INTO character_index_completed (
            book_id,issue_id,source_modified,
            source_size,index_version
        )
        VALUES (?,501,?,?,?)
    `,
		book.ID, book.Modified, book.Size,
		characterindex.IndexVersion,
	)

	exec(`
        INSERT INTO character_index_completed (
            book_id,issue_id,source_modified,
            source_size,index_version
        )
        VALUES (?,502,?,?,?)
    `,
		book.ID, book.Modified, book.Size,
		characterindex.IndexVersion,
	)

	job, err = store.Load(ctx, book.ID)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Complete(ctx, job); err != nil {
		t.Fatal(err)
	}

	request := func() []directoryCharacter {
		t.Helper()

		response := statisticsHTTPRequest(
			mux,
			"/api/realities/1/characters",
			"atlas-a",
			tokens["atlas-a"],
		)

		if response.Code != 200 {
			t.Fatalf(
				"HTTP %d: %s",
				response.Code,
				response.Body.String(),
			)
		}

		var body struct {
			Characters    []directoryCharacter `json:"characters"`
			MatchedIssues int                  `json:"matchedIssues"`
			IndexedIssues int                  `json:"indexedIssues"`
		}

		if err := json.Unmarshal(
			response.Body.Bytes(), &body,
		); err != nil {
			t.Fatal(err)
		}

		t.Logf(
			"matched=%d indexed=%d characters=%d",
			body.MatchedIssues,
			body.IndexedIssues,
			len(body.Characters),
		)

		return body.Characters
	}

	t.Run("verified omnibus association", func(t *testing.T) {
		characters := request()

		if len(characters) != 1 ||
			characters[0].ID != 9001 {
			t.Fatalf(
				"unexpected Atlas characters: %+v",
				characters,
			)
		}
	})

	t.Run("metadata correction hides obsolete results", func(t *testing.T) {
		exec(`
            UPDATE collected_edition_issues
            SET reference_json=json_set(
                reference_json,
                '$.gcdId','999'
            )
            WHERE book_id='atlas-collection'
              AND position=1
        `)

		if characters := request(); len(characters) != 0 {
			t.Fatal("obsolete identity remained visible")
		}
	})
}
