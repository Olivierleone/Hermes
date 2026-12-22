package database

import (
	"database/sql"
	"fmt"
)

// migrateCharacters initializes metadata-backed character discovery
// and separate, unverified visual recognition storage.
func migrateCharacters(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS characters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider TEXT NOT NULL,
    external_id TEXT NOT NULL,
    name TEXT NOT NULL,
    publisher TEXT NOT NULL DEFAULT '',
    aliases_json TEXT NOT NULL DEFAULT '[]',
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK(length(trim(provider)) > 0),
    CHECK(length(trim(external_id)) > 0),
    CHECK(length(trim(name)) > 0),

    UNIQUE(provider, external_id)
);

CREATE INDEX IF NOT EXISTS idx_characters_name
ON characters(name COLLATE NOCASE);


CREATE TABLE IF NOT EXISTS character_variants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id INTEGER NOT NULL,
    franchise TEXT NOT NULL,
    designation TEXT NOT NULL,
    variant_key TEXT NOT NULL DEFAULT 'default',
    display_name TEXT NOT NULL,
    provenance TEXT NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK(length(trim(franchise)) > 0),
    CHECK(length(trim(designation)) > 0),
    CHECK(length(trim(variant_key)) > 0),

    UNIQUE(character_id, franchise, designation, variant_key),
    UNIQUE(id, character_id),

    FOREIGN KEY(character_id)
        REFERENCES characters(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_character_variants_reality
ON character_variants(franchise, designation);


CREATE TABLE IF NOT EXISTS character_references (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id INTEGER NOT NULL,
    variant_id INTEGER,

    source TEXT NOT NULL,
    source_url TEXT NOT NULL DEFAULT '',
    appearance TEXT NOT NULL DEFAULT '',

    cache_key TEXT,
    content_sha256 TEXT,
    width INTEGER,
    height INTEGER,

    status TEXT NOT NULL DEFAULT 'pending'
        CHECK(status IN (
            'pending',
            'ready',
            'missing',
            'rejected',
            'failed'
        )),

    verification TEXT NOT NULL DEFAULT 'unverified'
        CHECK(verification IN (
            'unverified',
            'verified',
            'rejected'
        )),

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK(width IS NULL OR width > 0),
    CHECK(height IS NULL OR height > 0),

    FOREIGN KEY(character_id)
        REFERENCES characters(id)
        ON DELETE CASCADE,

    FOREIGN KEY(variant_id, character_id)
        REFERENCES character_variants(id, character_id)
        ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_character_reference_identity
ON character_references(
    character_id,
    COALESCE(variant_id, 0),
    source,
    source_url
);

CREATE INDEX IF NOT EXISTS idx_character_references_pending
ON character_references(status, id);


CREATE TABLE IF NOT EXISTS character_issue_appearances (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id INTEGER NOT NULL,
    variant_id INTEGER,
    book_id TEXT NOT NULL,

    source TEXT NOT NULL,
    external_issue_id TEXT NOT NULL DEFAULT '',

    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK(source_size >= 0),

    UNIQUE(
        character_id,
        book_id,
        source,
        external_issue_id
    ),

    FOREIGN KEY(character_id)
        REFERENCES characters(id)
        ON DELETE CASCADE,

    FOREIGN KEY(book_id)
        REFERENCES books(id)
        ON DELETE CASCADE,

    FOREIGN KEY(variant_id, character_id)
        REFERENCES character_variants(id, character_id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_character_appearances_book
ON character_issue_appearances(book_id);

CREATE INDEX IF NOT EXISTS idx_character_appearances_character
ON character_issue_appearances(character_id, book_id);


CREATE TABLE IF NOT EXISTS character_page_proposals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id TEXT NOT NULL,
    character_id INTEGER,

    page INTEGER NOT NULL CHECK(page > 0),
    region_key TEXT NOT NULL,

    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL CHECK(source_size >= 0),

    pipeline_version TEXT NOT NULL,

    regions_json TEXT NOT NULL,
    evidence_json TEXT NOT NULL DEFAULT '{}',

    similarity REAL
        CHECK(similarity IS NULL OR similarity BETWEEN -1 AND 1),

    margin REAL
        CHECK(margin IS NULL OR margin BETWEEN 0 AND 2),

    status TEXT NOT NULL DEFAULT 'review_only'
        CHECK(status IN (
            'review_only',
            'rejected'
        )),

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),

    UNIQUE(
        book_id,
        source_modified,
        source_size,
        pipeline_version,
        page,
        region_key
    ),

    FOREIGN KEY(book_id)
        REFERENCES books(id)
        ON DELETE CASCADE,

    FOREIGN KEY(character_id)
        REFERENCES characters(id)
        ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_character_proposals_book
ON character_page_proposals(
    book_id,
    source_modified,
    source_size,
    page
);
`)

	if err != nil {
		return fmt.Errorf("create character storage: %w", err)
	}

	if _, err := tx.Exec(`

        CREATE TABLE IF NOT EXISTS character_index_completed (
            book_id TEXT NOT NULL,
            issue_id INTEGER NOT NULL CHECK(issue_id > 0),
            source_modified INTEGER NOT NULL,
            source_size INTEGER NOT NULL,
            index_version INTEGER NOT NULL,
            completed_at INTEGER NOT NULL DEFAULT (unixepoch()),

            PRIMARY KEY(book_id,issue_id),

            FOREIGN KEY(book_id)
                REFERENCES books(id)
                ON DELETE CASCADE
        );

        CREATE TABLE IF NOT EXISTS character_provider_details (
            provider TEXT NOT NULL,
            external_id TEXT NOT NULL,
            image_url TEXT NOT NULL DEFAULT '',
            fetched_at INTEGER NOT NULL DEFAULT (unixepoch()),

            PRIMARY KEY(provider,external_id)
        );


        CREATE TABLE IF NOT EXISTS character_discovery_jobs (
            book_id TEXT PRIMARY KEY,
            source_modified INTEGER NOT NULL,
            source_size INTEGER NOT NULL,
            fingerprint TEXT NOT NULL,
            resolver_version INTEGER NOT NULL,

            status TEXT NOT NULL DEFAULT 'pending'
                CHECK(status IN (
                    'pending','resolved',
                    'failed','completed'
                )),

            issue_ids_json TEXT NOT NULL DEFAULT '[]',
            attempts INTEGER NOT NULL DEFAULT 0
                CHECK(attempts >= 0),

            next_attempt_at INTEGER NOT NULL DEFAULT 0,
            updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

            FOREIGN KEY(book_id)
                REFERENCES books(id)
                ON DELETE CASCADE
        );

        CREATE TABLE IF NOT EXISTS character_discovery_identities (
            book_id TEXT NOT NULL,
            fingerprint TEXT NOT NULL,
            gcd_id TEXT NOT NULL,
            metron_id INTEGER NOT NULL CHECK(metron_id > 0),
            PRIMARY KEY(book_id,gcd_id),
            UNIQUE(book_id,metron_id),
            FOREIGN KEY(book_id)
                REFERENCES character_discovery_jobs(book_id)
                ON DELETE CASCADE
        );

        CREATE INDEX IF NOT EXISTS
            idx_character_discovery_gcd
        ON character_discovery_identities(gcd_id,book_id);

        CREATE INDEX IF NOT EXISTS
            idx_character_discovery_due
        ON character_discovery_jobs(
            status,next_attempt_at,book_id
        );

    `); err != nil {
		return err
	}

	return tx.Commit()
}
