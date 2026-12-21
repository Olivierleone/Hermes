package database

import "database/sql"

// migrateJourneys deliberately retains identities independently of disposable
// catalog rows. Catalog refreshes must never delete a reader's completion.
func migrateJourneys(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS issue_identities (
 id TEXT PRIMARY KEY,
 reference_json TEXT NOT NULL,
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
INSERT OR IGNORE INTO issue_identities(id, reference_json)
 SELECT identity_hash, reference_json FROM catalog_comics;
CREATE TRIGGER IF NOT EXISTS retain_catalog_issue_identity
AFTER INSERT ON catalog_comics BEGIN
 INSERT OR IGNORE INTO issue_identities(id, reference_json)
 VALUES (NEW.identity_hash, NEW.reference_json);
END;
CREATE TABLE IF NOT EXISTS user_issue_progress (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 issue_id TEXT NOT NULL REFERENCES issue_identities(id),
 completed INTEGER NOT NULL DEFAULT 0 CHECK(completed IN (0,1)),
 updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(user_id, issue_id)
);
CREATE TABLE IF NOT EXISTS reading_journeys (
 id TEXT PRIMARY KEY,
 source_id TEXT NOT NULL,
 source_path TEXT NOT NULL,
 name TEXT NOT NULL,
 source_version TEXT NOT NULL DEFAULT '',
 UNIQUE(source_id, source_path)
);
CREATE TABLE IF NOT EXISTS journey_steps (
 journey_id TEXT NOT NULL REFERENCES reading_journeys(id),
 id TEXT NOT NULL,
 issue_id TEXT NOT NULL REFERENCES issue_identities(id),
 position INTEGER NOT NULL CHECK(position > 0),
 active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1)),
 PRIMARY KEY(journey_id, id)
);
CREATE INDEX IF NOT EXISTS idx_journey_steps_position ON journey_steps(journey_id, active, position);
CREATE TABLE IF NOT EXISTS user_journeys (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 journey_id TEXT NOT NULL REFERENCES reading_journeys(id),
 step_id TEXT NOT NULL,
 updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(user_id, journey_id),
 FOREIGN KEY(journey_id, step_id) REFERENCES journey_steps(journey_id, id)
);
CREATE TABLE IF NOT EXISTS user_journey_steps (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 journey_id TEXT NOT NULL,
 step_id TEXT NOT NULL,
 skipped INTEGER NOT NULL DEFAULT 0 CHECK(skipped IN (0,1)),
 book_id TEXT REFERENCES books(id) ON DELETE SET NULL,
 PRIMARY KEY(user_id, journey_id, step_id),
 FOREIGN KEY(journey_id, step_id) REFERENCES journey_steps(journey_id, id)
);
CREATE TABLE IF NOT EXISTS issue_edition_segments (
 issue_id TEXT NOT NULL REFERENCES issue_identities(id),
 book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
 segment INTEGER NOT NULL CHECK(segment > 0),
 page_start INTEGER CHECK(page_start >= 1),
 page_end INTEGER CHECK(page_end >= page_start),
 cover_page INTEGER CHECK(cover_page >= 1),
 identity_evidence TEXT NOT NULL,
 start_evidence TEXT NOT NULL DEFAULT '',
 end_evidence TEXT NOT NULL DEFAULT '',
 cover_evidence TEXT NOT NULL DEFAULT '',
 source_modified INTEGER NOT NULL,
 source_size INTEGER NOT NULL,
 shared_pages INTEGER NOT NULL DEFAULT 0 CHECK(shared_pages IN (0,1)),
 updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(issue_id, book_id, segment),
 CHECK(page_end IS NULL OR page_start IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS idx_issue_segments_book ON issue_edition_segments(book_id);
CREATE INDEX IF NOT EXISTS idx_collected_issue_reference ON collected_edition_issues(reference_json);
CREATE INDEX IF NOT EXISTS idx_issue_identity_reference ON issue_identities(reference_json);
CREATE TABLE IF NOT EXISTS issue_cover_overrides (
 issue_id TEXT PRIMARY KEY REFERENCES issue_identities(id),
 image BLOB NOT NULL CHECK(length(image)<=524288),
 evidence TEXT NOT NULL DEFAULT 'manual_upload',
 updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE IF NOT EXISTS issue_cover_page_overrides (
 issue_id TEXT NOT NULL REFERENCES issue_identities(id),
 book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
 segment INTEGER NOT NULL CHECK(segment BETWEEN 1 AND 1000),
 cover_page INTEGER NOT NULL CHECK(cover_page >= 1),
 source_modified INTEGER NOT NULL,
 source_size INTEGER NOT NULL,
 updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(issue_id, book_id, segment)
);
CREATE INDEX IF NOT EXISTS idx_issue_cover_page_book
 ON issue_cover_page_overrides(book_id);

CREATE TABLE IF NOT EXISTS user_journey_resume (
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 journey_id TEXT NOT NULL,
 step_id TEXT NOT NULL,
 book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
 page INTEGER NOT NULL CHECK(page>=1),
 source_modified INTEGER NOT NULL,
 source_size INTEGER NOT NULL,
 PRIMARY KEY(user_id,journey_id,step_id),
 FOREIGN KEY(journey_id,step_id) REFERENCES journey_steps(journey_id,id)
);
`)
	if err != nil {
		return err
	}
	return tx.Commit()
}
