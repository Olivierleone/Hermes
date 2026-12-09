package database

import "database/sql"

// migrateCatalog initializes external reading-list storage.
//
// Catalog identities remain independent of locally owned
// comics, saved timelines and reading progress.
func migrateCatalog(db *sql.DB) error {
	tx, err := db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS catalog_sources (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    reference TEXT NOT NULL,
    version TEXT NOT NULL DEFAULT '',
    indexed_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS catalog_reading_lists (
    id INTEGER PRIMARY KEY,
    source_id TEXT NOT NULL,
    source_path TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    publisher_hint TEXT NOT NULL DEFAULT '',
    start_year INTEGER,
    entry_count INTEGER NOT NULL CHECK(entry_count > 0),

    UNIQUE(source_id, source_path),

    FOREIGN KEY(source_id)
        REFERENCES catalog_sources(id)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS catalog_comics (
    id INTEGER PRIMARY KEY,
    identity_hash TEXT NOT NULL UNIQUE,

    series_name TEXT NOT NULL,
    issue_number TEXT NOT NULL,
    number_kind TEXT NOT NULL DEFAULT 'unknown',
    publisher TEXT NOT NULL DEFAULT '',

    series_start_year INTEGER,
    run_volume INTEGER,
    publication_year INTEGER,

    match_key TEXT NOT NULL,
    reference_json TEXT NOT NULL,
    external_references TEXT NOT NULL DEFAULT '[]'
);

CREATE TABLE IF NOT EXISTS catalog_reading_entries (
    list_id INTEGER NOT NULL,
    position INTEGER NOT NULL CHECK(position > 0),
    comic_id INTEGER NOT NULL,
    raw_volume TEXT NOT NULL DEFAULT '',
    raw_year TEXT NOT NULL DEFAULT '',

    PRIMARY KEY(list_id, position),

    FOREIGN KEY(list_id)
        REFERENCES catalog_reading_lists(id)
        ON DELETE CASCADE,

    FOREIGN KEY(comic_id)
        REFERENCES catalog_comics(id)
        ON DELETE RESTRICT
) WITHOUT ROWID;

CREATE INDEX IF NOT EXISTS idx_catalog_lists_name
ON catalog_reading_lists(name COLLATE NOCASE);

CREATE INDEX IF NOT EXISTS idx_catalog_lists_publisher
ON catalog_reading_lists(publisher_hint);

CREATE INDEX IF NOT EXISTS idx_catalog_comics_match
ON catalog_comics(match_key);

CREATE INDEX IF NOT EXISTS idx_catalog_entries_comic
ON catalog_reading_entries(comic_id, list_id);
`)

	if err != nil {
		return err
	}

	return tx.Commit()
}
