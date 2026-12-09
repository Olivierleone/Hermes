package database

import "database/sql"

// migrateUniverses initializes persistent franchise membership
// independently of series grouping and reading timelines.
func migrateUniverses(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS comic_universes (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL COLLATE NOCASE UNIQUE
        CHECK(length(trim(name)) BETWEEN 1 AND 200),
    description TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL
        CHECK(kind IN ('franchise', 'custom')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS comic_universe_memberships (
    universe_id TEXT NOT NULL,
    book_id TEXT NOT NULL,
    source TEXT NOT NULL
        CHECK(source IN ('automatic', 'manual')),
    evidence TEXT NOT NULL DEFAULT '',
    source_modified INTEGER,
    source_size INTEGER,
    rule_version INTEGER,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),

    PRIMARY KEY(universe_id, book_id, source),

    FOREIGN KEY(universe_id)
        REFERENCES comic_universes(id) ON DELETE CASCADE,

    FOREIGN KEY(book_id)
        REFERENCES books(id) ON DELETE CASCADE,

    CHECK(
        source = 'manual'
        OR (
            source_modified IS NOT NULL
            AND source_size IS NOT NULL
            AND rule_version IS NOT NULL
        )
    )
);

CREATE INDEX IF NOT EXISTS idx_universe_memberships_book
ON comic_universe_memberships(book_id, source);

CREATE TABLE IF NOT EXISTS comic_universe_manual_modes (
    book_id TEXT PRIMARY KEY,
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(book_id)
        REFERENCES books(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS universe_timelines (
    universe_id TEXT NOT NULL,
    timeline_id TEXT NOT NULL,

    PRIMARY KEY(universe_id, timeline_id),

    FOREIGN KEY(universe_id)
        REFERENCES comic_universes(id) ON DELETE CASCADE,

    FOREIGN KEY(timeline_id)
        REFERENCES reading_timelines(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_universe_timelines_timeline
ON universe_timelines(timeline_id);

INSERT OR IGNORE INTO comic_universes (id, name, kind)
VALUES
    ('marvel', 'Marvel', 'franchise'),
    ('dc', 'DC', 'franchise'),
    ('star-wars', 'Star Wars', 'franchise'),
    ('transformers', 'Transformers', 'franchise'),
    ('tmnt', 'Teenage Mutant Ninja Turtles', 'franchise'),
    ('hellboy', 'Hellboy', 'franchise'),
    ('gi-joe', 'G.I. Joe', 'franchise'),
    ('power-rangers', 'Power Rangers', 'franchise'),
    ('alien', 'Alien', 'franchise'),
    ('predator', 'Predator', 'franchise'),
    ('sonic', 'Sonic the Hedgehog', 'franchise'),
    ('godzilla', 'Godzilla', 'franchise'),
    ('doctor-who', 'Doctor Who', 'franchise'),
    ('star-trek', 'Star Trek', 'franchise'),
    ('spawn', 'Spawn', 'franchise'),
    ('invincible', 'Invincible', 'franchise'),
    ('walking-dead', 'The Walking Dead', 'franchise');
`)

	if err != nil {
		return err
	}

	return tx.Commit()
}
