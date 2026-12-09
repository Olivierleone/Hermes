package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"hermes/internal/database"
	"hermes/internal/offline"
)

// SetSynopsisProvider enables optional offline comic synopses.
// Called during startup before HTTP requests are accepted.
func (a *API) SetSynopsisProvider(
	provider *offline.SynopsisProvider,
) {
	a.synopsisProvider = provider
}

// getChronologySynopsis resolves an original comic reference
// from a chronology placement without opening local archives.
func (a *API) getChronologySynopsis(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	id := r.PathValue("id")

	if id == "" || len(id) > 200 {
		writeError(w, 400, "Invalid chronology placement")
		return
	}

	if a.synopsisProvider == nil ||
		a.offlineProvider == nil {
		writeJSON(w, 200, offline.SynopsisResult{
			Status: "unavailable",
		})
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(), 3*time.Second,
	)
	defer cancel()

	var reference database.ComicReference

	err := a.db.QueryRowContext(ctx, `
SELECT
    series_name,
    issue_number,
    number_kind,
    publisher,
    series_start_year,
    run_volume,
    publication_year
FROM chronology_placements
WHERE id = ?
`, id).Scan(
		&reference.Series,
		&reference.Number,
		&reference.NumberKind,
		&reference.Publisher,
		&reference.StartYear,
		&reference.RunVolume,
		&reference.PublicationYear,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Chronology placement not found")
		return
	}

	if err != nil {
		synopsisFailure(w, r, err)
		return
	}

	if reference.PublicationYear == nil {
		writeJSON(w, 200, offline.SynopsisResult{
			Status: "insufficient_identity",
		})
		return
	}

	result, err := a.synopsisProvider.LookupIssue(
		ctx,
		reference.Publisher,
		reference.Series,
		reference.Number,
		*reference.PublicationYear,
	)

	if err != nil {
		synopsisFailure(w, r, err)
		return
	}

	if result.Status != "candidate" {
		writeJSON(w, 200, result)
		return
	}

	verified, err := a.offlineProvider.VerifySynopsisIdentity(
		ctx, reference,
	)

	if err != nil {
		synopsisFailure(w, r, err)
		return
	}

	if !verified {
		writeJSON(w, 200, offline.SynopsisResult{
			Status: "uncertain",
		})
		return
	}

	// The catalog reference is unique. The wiki synopsis
	// remains an attributed cross-source candidate.
	result.Status = "catalog_supported"

	writeJSON(w, 200, result)
}

// synopsisFailure returns safe errors without disclosing paths
// or internal SQL statements to the client.
func synopsisFailure(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	if r.Context().Err() != nil {
		return
	}

	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, 503, "Synopsis lookup timed out")
		return
	}

	log.Printf("Chronology synopsis: %v", err)
	writeError(w, 500, "Unable to retrieve synopsis")
}
