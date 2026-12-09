package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// ErrInvalidCatalog identifies malformed catalog input.
var ErrInvalidCatalog = errors.New("invalid reading catalog")

// CatalogSource describes the origin and version of an
// externally supplied reading-order collection.
type CatalogSource struct {
	ID        string
	Name      string
	Reference string
	Version   string
}

// CatalogReadingList describes one ordered source document.
type CatalogReadingList struct {
	Path          string
	Name          string
	Description   string
	PublisherHint string
	StartYear     *int
	Entries       []CBLImportEntry
}

// CatalogIndexResult reports successful indexing statistics.
type CatalogIndexResult struct {
	Lists        int
	Entries      int
	UniqueComics int
}

// CatalogListProducer streams validated source documents
// into a catalog indexing transaction.
type CatalogListProducer func(
	yield func(CatalogReadingList) error,
) error

// catalogExternalReference retains an external identity
// independently of any local archive.
type catalogExternalReference struct {
	Name     string `json:"name"`
	SeriesID string `json:"seriesId"`
	IssueID  string `json:"issueId"`
}

// catalogIdentity creates a conservative deduplication key.
//
// Conflicting metadata or external identities remain separate.
// A shared external ID alone does not override disagreements
// about the actual referenced comic.
func catalogIdentity(
	item CBLImportEntry,
) (string, string, string, error) {
	var refs []catalogExternalReference

	if len(item.ExternalReferences) > 65536 {
		return "", "", "", ErrInvalidCatalog
	}

	if len(item.ExternalReferences) > 0 {
		if err := json.Unmarshal(
			item.ExternalReferences, &refs,
		); err != nil {
			return "", "", "", err
		}
	}

	if refs == nil {
		refs = make([]catalogExternalReference, 0)
	}

	if len(refs) > 32 {
		return "", "", "", ErrInvalidCatalog
	}

	for _, ref := range refs {
		if !chronologyTextValid(ref.Name, 100, true) ||
			!chronologyTextValid(ref.SeriesID, 200, false) ||
			!chronologyTextValid(ref.IssueID, 200, false) {
			return "", "", "", ErrInvalidCatalog
		}
	}

	sort.Slice(refs, func(i, j int) bool {
		a, b := refs[i], refs[j]

		if a.Name != b.Name {
			return a.Name < b.Name
		}

		if a.SeriesID != b.SeriesID {
			return a.SeriesID < b.SeriesID
		}

		return a.IssueID < b.IssueID
	})

	external, err := json.Marshal(refs)

	if err != nil {
		return "", "", "", err
	}

	reference, err := json.Marshal(item.Comic)

	if err != nil {
		return "", "", "", err
	}

	hash := sha256.New()
	hash.Write(reference)
	hash.Write([]byte{0})
	hash.Write(external)

	return hex.EncodeToString(hash.Sum(nil)),
		string(reference),
		string(external),
		nil
}

// validateCatalogList checks source document metadata
// before any reading-list positions are stored.
func validateCatalogList(list CatalogReadingList) error {
	if !chronologyTextValid(list.Path, 4000, true) ||
		!chronologyTextValid(list.Name, 200, true) ||
		!chronologyTextValid(list.Description, 10000, false) ||
		!chronologyTextValid(list.PublisherHint, 200, false) ||
		!chronologyYearValid(list.StartYear) ||
		len(list.Entries) == 0 ||
		len(list.Entries) > 10000 {
		return ErrInvalidCatalog
	}

	return nil
}

// validateCatalogEntry permits unnumbered source references
// while keeping their local matching status unresolved.
func validateCatalogEntry(item CBLImportEntry) error {
	comic := item.Comic

	if !chronologyTextValid(comic.Series, 500, true) ||
		!chronologyTextValid(comic.Number, 100, false) ||
		!chronologyTextValid(comic.Publisher, 200, false) ||
		!chronologyTextValid(comic.NumberKind, 30, false) ||
		!chronologyTextValid(item.RawVolume, 50, false) ||
		!chronologyTextValid(item.RawYear, 50, false) ||
		!chronologyYearValid(comic.StartYear) ||
		!chronologyYearValid(comic.PublicationYear) ||
		(comic.RunVolume != nil && *comic.RunVolume < 1) {
		return ErrInvalidCatalog
	}

	switch comic.NumberKind {
	case "", "unknown", "issue", "annual", "volume", "chapter":
	default:
		return ErrInvalidCatalog
	}

	return nil
}

// IndexCatalog atomically replaces one external catalog
// snapshot while deduplicating identical source identities.
//
// Local archives, saved timelines and reading progress are
// never modified by this operation.
func IndexCatalog(
	db *sql.DB,
	source CatalogSource,
	produce CatalogListProducer,
) (CatalogIndexResult, error) {
	return IndexCatalogContext(
		context.Background(), db, source, produce,
	)
}

// IndexCatalogContext supports cancellation of a catalog
// replacement without exposing a partially indexed snapshot.
func IndexCatalogContext(
	ctx context.Context,
	db *sql.DB,
	source CatalogSource,
	produce CatalogListProducer,
) (CatalogIndexResult, error) {
	var result CatalogIndexResult

	if produce == nil ||
		!chronologyTextValid(source.ID, 200, true) ||
		!chronologyTextValid(source.Name, 200, true) ||
		!chronologyTextValid(source.Reference, 2000, true) ||
		!chronologyTextValid(source.Version, 200, false) {
		return result, ErrInvalidCatalog
	}

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return result, err
	}

	defer tx.Rollback()

	var previousReference string

	err = tx.QueryRow(`
SELECT reference
FROM catalog_sources
WHERE id = ?
`, source.ID).Scan(&previousReference)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}

	if err == nil && previousReference != source.Reference {
		return result, ErrInvalidCatalog
	}

	_, err = tx.Exec(`
INSERT INTO catalog_sources (
    id, name, reference, version
)
VALUES (?, ?, ?, ?)

ON CONFLICT(id) DO UPDATE SET
    name = excluded.name,
    version = excluded.version,
    indexed_at = unixepoch()
`,
		source.ID,
		source.Name,
		source.Reference,
		source.Version,
	)

	if err != nil {
		return result, err
	}

	_, err = tx.Exec(`
DELETE FROM catalog_reading_lists
WHERE source_id = ?
`, source.ID)

	if err != nil {
		return result, err
	}

	listStatement, err := tx.Prepare(`
INSERT INTO catalog_reading_lists (
    source_id, source_path, name, description,
    publisher_hint, start_year, entry_count
)
VALUES (?, ?, ?, ?, ?, ?, ?)
`)

	if err != nil {
		return result, err
	}

	defer listStatement.Close()

	comicStatement, err := tx.Prepare(`
INSERT INTO catalog_comics (
    identity_hash,
    series_name,
    issue_number,
    number_kind,
    publisher,
    series_start_year,
    run_volume,
    publication_year,
    match_key,
    reference_json,
    external_references
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)

ON CONFLICT(identity_hash) DO NOTHING
`)

	if err != nil {
		return result, err
	}

	defer comicStatement.Close()

	lookupStatement, err := tx.Prepare(`
SELECT id FROM catalog_comics
WHERE identity_hash = ?
`)

	if err != nil {
		return result, err
	}

	defer lookupStatement.Close()

	entryStatement, err := tx.Prepare(`
INSERT INTO catalog_reading_entries (
    list_id, position, comic_id, raw_volume, raw_year
)
VALUES (?, ?, ?, ?, ?)
`)

	if err != nil {
		return result, err
	}

	defer entryStatement.Close()

	// Reuse already resolved identities throughout this
	// import to reduce repeated SQLite lookups.
	identities := make(map[string]int64)

	err = produce(func(list CatalogReadingList) error {
		if err := validateCatalogList(list); err != nil {
			return err
		}

		if result.Lists >= 10000 ||
			result.Entries+len(list.Entries) > 2000000 {
			return fmt.Errorf("catalog size limit exceeded")
		}

		inserted, err := listStatement.Exec(
			source.ID,
			list.Path,
			list.Name,
			list.Description,
			list.PublisherHint,
			list.StartYear,
			len(list.Entries),
		)

		if err != nil {
			return err
		}

		listID, err := inserted.LastInsertId()

		if err != nil {
			return err
		}

		for position, item := range list.Entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := validateCatalogEntry(item); err != nil {
				return err
			}

			hash, reference, external, err :=
				catalogIdentity(item)

			if err != nil {
				return err
			}

			comicID, exists := identities[hash]

			if !exists {
				comic := item.Comic

				_, err := comicStatement.Exec(
					hash,
					comic.Series,
					comic.Number,
					comic.NumberKind,
					comic.Publisher,
					comic.StartYear,
					comic.RunVolume,
					comic.PublicationYear,
					chronologyCandidateKey(
						comic.Series, comic.Number,
					),
					reference,
					external,
				)

				if err != nil {
					return err
				}

				err = lookupStatement.QueryRow(
					hash,
				).Scan(&comicID)

				if err != nil {
					return err
				}

				identities[hash] = comicID
			}

			_, err = entryStatement.Exec(
				listID,
				position+1,
				comicID,
				item.RawVolume,
				item.RawYear,
			)

			if err != nil {
				return err
			}

			result.Entries++
		}

		result.Lists++

		return nil
	})

	if err != nil {
		return CatalogIndexResult{}, err
	}

	if result.Lists == 0 {
		return CatalogIndexResult{}, ErrInvalidCatalog
	}

	// Remove external identities no longer referenced
	// by any catalog source.
	_, err = tx.Exec(`
DELETE FROM catalog_comics
WHERE NOT EXISTS (
    SELECT 1
    FROM catalog_reading_entries e
    WHERE e.comic_id = catalog_comics.id
)
`)

	if err != nil {
		return CatalogIndexResult{}, err
	}

	result.UniqueComics = len(identities)

	if err := tx.Commit(); err != nil {
		return CatalogIndexResult{}, err
	}

	return result, nil
}
