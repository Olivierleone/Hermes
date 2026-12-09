package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// auditCheck describes a database integrity assertion.
type auditCheck struct {
	Name  string
	Query string
}

// main performs read-only SQLite integrity verification
// without migrating or modifying the library database.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: integrity-audit <database>")
	}

	absolute, err := filepath.Abs(os.Args[1])

	if err != nil {
		log.Fatal(err)
	}

	info, err := os.Stat(absolute)

	if err != nil || !info.Mode().IsRegular() {
		log.Fatal("Existing database required")
	}

	uri := url.URL{
		Scheme:   "file",
		Path:     filepath.ToSlash(absolute),
		RawQuery: "mode=ro",
	}

	// Windows file URIs require an absolute drive path.
	if filepath.VolumeName(absolute) != "" &&
		uri.Path[0] != '/' {
		uri.Path = "/" + uri.Path
	}

	db, err := sql.Open("sqlite", uri.String())

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	db.SetMaxOpenConns(1)

	if _, err := db.Exec(
		"PRAGMA query_only=ON",
	); err != nil {
		log.Fatal(err)
	}

	failures := 0

	fmt.Println("=== HERMES DATA INTEGRITY AUDIT ===")

	var integrity string

	err = db.QueryRow(
		"PRAGMA integrity_check",
	).Scan(&integrity)

	if err != nil || integrity != "ok" {
		fmt.Printf("FAIL SQLite integrity: %s %v\n",
			integrity, err)
		failures++
	} else {
		fmt.Println("PASS SQLite integrity")
	}

	rows, err := db.Query("PRAGMA foreign_key_check")

	if err != nil {
		log.Fatal(err)
	}

	violations := 0

	for rows.Next() {
		violations++
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	rows.Close()

	if violations > 0 {
		fmt.Printf("FAIL Foreign keys: %d\n", violations)
		failures++
	} else {
		fmt.Println("PASS Foreign keys")
	}

	checks := []auditCheck{
		{
			"Orphaned catalog entries",
			`SELECT COUNT(*)
             FROM catalog_reading_entries e
             LEFT JOIN catalog_comics c
                ON c.id = e.comic_id
             WHERE c.id IS NULL`,
		},
		{
			"Unused catalog identities",
			`SELECT COUNT(*)
             FROM catalog_comics c
             WHERE NOT EXISTS (
                SELECT 1 FROM catalog_reading_entries e
                WHERE e.comic_id = c.id
             )`,
		},
		{
			"Incorrect catalog entry counts",
			`SELECT COUNT(*)
             FROM catalog_reading_lists l
             WHERE l.entry_count <> (
                SELECT COUNT(*)
                FROM catalog_reading_entries e
                WHERE e.list_id = l.id
             )`,
		},
		{
			"Noncontiguous catalog positions",
			`SELECT COUNT(*) FROM (
                SELECT list_id
                FROM catalog_reading_entries
                GROUP BY list_id
                HAVING MIN(position) <> 1
                    OR MAX(position) <> COUNT(*)
             )`,
		},
		{
			"Invalid catalog match links",
			`SELECT COUNT(*)
             FROM catalog_comic_matches m
             WHERE
                (m.status = 'matched'
                    AND m.book_id IS NULL)
                OR
                (m.status <> 'matched'
                    AND m.book_id IS NOT NULL)`,
		},
		{
			"Orphaned reading progress",
			`SELECT COUNT(*)
             FROM reading_progress p
             LEFT JOIN books b ON b.id = p.book_id
             WHERE b.id IS NULL`,
		},
		{
			"Duplicate timeline positions",
			`SELECT COUNT(*) FROM (
                SELECT timeline_id, position
                FROM reading_timeline_entries
                GROUP BY timeline_id, position
                HAVING COUNT(*) > 1
             )`,
		},
		{
			"Self-referencing chronology connections",
			`SELECT COUNT(*)
             FROM chronology_connections
             WHERE from_placement_id = to_placement_id`,
		},
		{
			"Chronology dates reversed",
			`SELECT COUNT(*)
             FROM chronology_placements
             WHERE fictional_start_year IS NOT NULL
               AND fictional_end_year IS NOT NULL
               AND fictional_start_year > fictional_end_year`,
		},
	}

	for _, check := range checks {
		var count int

		err := db.QueryRow(check.Query).Scan(&count)

		if err != nil {
			fmt.Printf("ERROR %s: %v\n", check.Name, err)
			failures++
			continue
		}

		if count != 0 {
			fmt.Printf("FAIL %s: %d\n", check.Name, count)
			failures++
		} else {
			fmt.Printf("PASS %s\n", check.Name)
		}
	}

	fmt.Println("\n=== DATABASE COUNTS ===")

	tables := []string{
		"books",
		"reading_progress",
		"reading_timelines",
		"reading_timeline_entries",
		"comic_universes",
		"universe_continuities",
		"chronology_placements",
		"chronology_connections",
		"catalog_sources",
		"catalog_reading_lists",
		"catalog_comics",
		"catalog_reading_entries",
		"catalog_comic_matches",
	}

	for _, table := range tables {
		var count int64

		err := db.QueryRow(
			"SELECT COUNT(*) FROM " + table,
		).Scan(&count)

		if err != nil {
			fmt.Printf("ERROR %s: %v\n", table, err)
			failures++
			continue
		}

		fmt.Printf("%-30s %d\n", table, count)
	}

	fmt.Println("\n=== MATCHING STATE ===")

	for _, table := range []string{
		"catalog_matching_state",
		"chronology_matching_state",
	} {
		var dirty bool

		err := db.QueryRow(
			"SELECT dirty FROM " + table +
				" WHERE id = 1",
		).Scan(&dirty)

		if err != nil {
			fmt.Printf("ERROR %s: %v\n", table, err)
			failures++
			continue
		}

		fmt.Printf("%s pending: %t\n", table, dirty)
	}

	fmt.Printf(
		"\nDatabase size: %.2f MiB\n",
		float64(info.Size())/1048576,
	)

	fmt.Printf("Integrity failures: %d\n", failures)

	if failures > 0 {
		os.Exit(1)
	}

	fmt.Println("RESULT: PASS")
}
