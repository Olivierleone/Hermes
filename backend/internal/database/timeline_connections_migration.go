package database

import (
	"database/sql"
	"fmt"
)

// migrateTimelineConnections adds explicit relationships
// between timeline entries without inventing reading order.
func migrateTimelineConnections(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS reading_timeline_connections (
    id TEXT PRIMARY KEY,

    timeline_id TEXT NOT NULL,
    from_entry_id TEXT NOT NULL,
    to_entry_id TEXT NOT NULL,

    relationship TEXT NOT NULL CHECK (
        relationship IN (
            'continues',
            'prequel',
            'sequel',
            'tie_in',
            'crossover',
            'spin_off',
            'alternate_universe'
        )
    ),

    provenance TEXT NOT NULL DEFAULT 'manual'
        CHECK (
            provenance IN (
                'manual',
                'curated',
                'metadata'
            )
        ),

    source_reference TEXT NOT NULL DEFAULT ''
        CHECK (length(source_reference) <= 2000),

    confirmed INTEGER NOT NULL DEFAULT 0
        CHECK (confirmed IN (0, 1)),

    notes TEXT NOT NULL DEFAULT ''
        CHECK (length(notes) <= 10000),

    created_at INTEGER NOT NULL DEFAULT (unixepoch()),

    CHECK (from_entry_id <> to_entry_id),

    UNIQUE (
        timeline_id,
        from_entry_id,
        to_entry_id,
        relationship
    ),

    FOREIGN KEY(timeline_id)
        REFERENCES reading_timelines(id)
        ON DELETE CASCADE,

    FOREIGN KEY(from_entry_id)
        REFERENCES reading_timeline_entries(id)
        ON DELETE CASCADE,

    FOREIGN KEY(to_entry_id)
        REFERENCES reading_timeline_entries(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_timeline_connections_from
ON reading_timeline_connections(from_entry_id);

CREATE INDEX IF NOT EXISTS idx_timeline_connections_to
ON reading_timeline_connections(to_entry_id);

CREATE TRIGGER IF NOT EXISTS trg_timeline_connection_insert
BEFORE INSERT ON reading_timeline_connections
WHEN NOT EXISTS (
    SELECT 1
    FROM reading_timeline_entries a
    JOIN reading_timeline_entries b
      ON b.timeline_id = a.timeline_id
    WHERE a.id = NEW.from_entry_id
      AND b.id = NEW.to_entry_id
      AND a.timeline_id = NEW.timeline_id
)
BEGIN
    SELECT RAISE(ABORT, 'timeline connection mismatch');
END;

CREATE TRIGGER IF NOT EXISTS trg_timeline_connection_update
BEFORE UPDATE ON reading_timeline_connections
WHEN NOT EXISTS (
    SELECT 1
    FROM reading_timeline_entries a
    JOIN reading_timeline_entries b
      ON b.timeline_id = a.timeline_id
    WHERE a.id = NEW.from_entry_id
      AND b.id = NEW.to_entry_id
      AND a.timeline_id = NEW.timeline_id
)
BEGIN
    SELECT RAISE(ABORT, 'timeline connection mismatch');
END;

CREATE TRIGGER IF NOT EXISTS trg_timeline_entry_membership
BEFORE UPDATE OF timeline_id ON reading_timeline_entries
WHEN OLD.timeline_id <> NEW.timeline_id
BEGIN
    SELECT RAISE(ABORT, 'timeline entry membership is immutable');
END;
`)

	if err != nil {
		return fmt.Errorf("create timeline connections: %w", err)
	}

	return nil
}
