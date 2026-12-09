package database

// bookDisplayTitle returns the effective display title.
//
// Manual titles take priority over generated numbered titles,
// extracted metadata and original archive filenames.
// Manual corrections remain valid across archive rescans.
func bookDisplayTitle(alias string) string {
	return `COALESCE((
    SELECT CASE
        WHEN o.title IS NOT NULL
        THEN o.title

        WHEN TRIM(COALESCE(o.series, m.series, '')) != ''
         AND TRIM(COALESCE(o.number, m.number, '')) != ''
        THEN CASE COALESCE(o.number_kind, c.number_kind, '')
            WHEN 'volume' THEN
                COALESCE(o.series, m.series) || ' Vol. ' ||
                COALESCE(o.number, m.number)
            WHEN 'chapter' THEN
                COALESCE(o.series, m.series) || ' Ch. ' ||
                COALESCE(o.number, m.number)
            WHEN 'issue' THEN
                COALESCE(o.series, m.series) || ' #' ||
                COALESCE(o.number, m.number)
            ELSE COALESCE(NULLIF(TRIM(m.title), ''), src.title)
        END

        ELSE COALESCE(NULLIF(TRIM(m.title), ''), src.title)
    END
    FROM books src
    LEFT JOIN book_metadata m
        ON m.book_id = src.id
        AND m.source_modified = src.modified
        AND m.source_size = src.size
    LEFT JOIN book_series_context c
        ON c.book_id = m.book_id
        AND c.source_modified = m.source_modified
        AND c.source_size = m.source_size
    LEFT JOIN book_metadata_overrides o
        ON o.book_id = src.id
    WHERE src.id = ` + alias + `.id
), ` + alias + `.title)`
}
