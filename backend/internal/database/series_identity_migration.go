package database

import "database/sql"

// migrateSeriesIdentityOverrides stores confirmed series
// identities independently of automatically extracted metadata.
func migrateSeriesIdentityOverrides(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS series_identity_overrides (
    series_id TEXT PRIMARY KEY,

    publisher TEXT NOT NULL DEFAULT '',

    start_year INTEGER NOT NULL
        CHECK(start_year BETWEEN 1 AND 9999),

    end_year INTEGER
        CHECK(end_year BETWEEN 1 AND 9999),

    run_volume INTEGER
        CHECK(run_volume BETWEEN 1 AND 999999),

    evidence TEXT NOT NULL
        CHECK(length(trim(evidence)) > 0),

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK(end_year IS NULL OR end_year >= start_year),

    FOREIGN KEY(series_id) REFERENCES series(id)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS series_identity_members (
    series_id TEXT NOT NULL,
    book_id TEXT NOT NULL,
    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,

    PRIMARY KEY(series_id, book_id),

    FOREIGN KEY(series_id)
        REFERENCES series_identity_overrides(series_id)
        ON DELETE CASCADE,

    FOREIGN KEY(book_id)
        REFERENCES books(id)
        ON DELETE CASCADE
) WITHOUT ROWID;

CREATE TRIGGER IF NOT EXISTS series_identity_catalog_insert
AFTER INSERT ON series_identity_overrides
BEGIN
    UPDATE catalog_matching_state SET dirty = 1 WHERE id = 1;
    UPDATE chronology_matching_state SET dirty = 1 WHERE id = 1;
END;

CREATE TRIGGER IF NOT EXISTS series_identity_catalog_update
AFTER UPDATE ON series_identity_overrides
BEGIN
    UPDATE catalog_matching_state SET dirty = 1 WHERE id = 1;
    UPDATE chronology_matching_state SET dirty = 1 WHERE id = 1;
END;

CREATE TRIGGER IF NOT EXISTS series_identity_catalog_delete
AFTER DELETE ON series_identity_overrides
BEGIN
    UPDATE catalog_matching_state SET dirty = 1 WHERE id = 1;
    UPDATE chronology_matching_state SET dirty = 1 WHERE id = 1;
END;
`)
	return err
}
