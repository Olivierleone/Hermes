package database

import "database/sql"

// migrateTimelineIndexes optimizes timeline relationship lookups.
func migrateTimelineIndexes(db *sql.DB) error {
	_, err := db.Exec(`
CREATE INDEX IF NOT EXISTS idx_timeline_connections_timeline
ON reading_timeline_connections(timeline_id)
`)

	return err
}
