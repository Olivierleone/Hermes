package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hermes/internal/activity"
	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/omnibus"
	"log"
	"net/http"
	"os"
	"time"
)

func (a *API) analysisFingerprint(book database.BookRecord) string {
	snapshot := ""
	if a.offlineProvider != nil {
		snapshot = a.offlineProvider.Snapshot
	}
	ocrMode := "disabled"
	if a.ocr != nil {
		ocrMode = omnibus.OCRVersion

		if numberedRecognitionEnabled() {
			ocrMode += ":" + omnibus.NumberedRecognitionVersion
		}
	}
	if artworkRecognitionEnabled() {
		_, fingerprint, _ := a.analysisArtworkReferences(book)
		ocrMode += ":artwork:" + fingerprint

		if collectionArtworkRecoveryEnabled() {
			ocrMode += ":" +
				omnibus.CollectionGapVersion + ":" +
				omnibus.CollectionArtworkRecoveryVersion + ":" +
				omnibus.CollectionArtworkStateVersion
		}

	}

	collectionCtx, collectionCancel := context.WithTimeout(
		context.Background(), time.Second,
	)
	defer collectionCancel()

	collection, collectionErr := a.readArtworkCollection(
		collectionCtx, book,
	)

	if collectionErr == nil {
		ocrMode += ":collection:" + collection.Fingerprint
	}

	hash := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d\x00%d\x00%s\x00%s\x00%s", book.ID, book.Path, book.Modified, book.Size, omnibus.DetectorVersion, snapshot, ocrMode)))
	return hex.EncodeToString(hash[:])
}
func (a *API) omnibusAnalysis(w http.ResponseWriter, r *http.Request) {
	if identity(r).Role != "admin" {
		writeError(w, 403, "Administrator required")
		return
	}
	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	var kind string
	if a.db.QueryRowContext(r.Context(), `SELECT l.type FROM libraries l JOIN books b ON b.library_id=l.id WHERE b.id=?`, book.ID).Scan(&kind) != nil || kind != "comics" {
		writeError(w, 400, "Analysis is available only for comic libraries")
		return
	}
	if r.Method == "POST" {
		if _, ok := a.authorizeReaderArchive(w, book); !ok {
			return
		}
		if err := database.ScheduleOmnibusAnalysis(r.Context(), a.db, book.ID, a.analysisFingerprint(book), omnibus.DetectorVersion); err != nil {
			writeError(w, 409, "Unable to schedule analysis; source unavailable or queue full")
			return
		}
	}
	job, err := database.GetOmnibusAnalysis(r.Context(), a.db, book.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, 200, map[string]string{"status": "not_requested"})
		} else {
			writeError(w, 503, "Analysis status unavailable")
		}
		return
	}
	if job.Fingerprint != a.analysisFingerprint(book) {
		writeJSON(w, 200, map[string]string{"status": "stale"})
		return
	}
	var checkpoint analysisCheckpoint
	if json.Unmarshal(job.Checkpoint, &checkpoint) != nil {
		writeError(w, 503, "Analysis checkpoint unavailable")
		return
	}
	if job.Status == "complete" {
		checkpoint.Catalog = a.analysisCatalog(r.Context(), book.ID)

		if err := refreshCheckpointEvidence(&checkpoint); err != nil {
			writeError(w, 503, "Recognition evidence unavailable")
			return
		}
	}

	var issueSuggestions []omnibus.IssueProposal

	if job.Status == "complete" &&
		checkpoint.Catalog != nil &&
		(checkpoint.Catalog.Status == "matched" ||
			checkpoint.Catalog.Status == "family_confirmed") &&
		checkpoint.Selection != nil {

		issueSuggestions = checkpoint.Selection.IssueProposals
	}

	writeJSON(w, 200, map[string]any{
		"issueSuggestions": issueSuggestions,
		"status":           job.Status, "version": job.Version, "nextPage": checkpoint.NextPage, "totalPages": book.PageCount, "skippedPages": len(checkpoint.Skipped), "proposals": job.Proposals, "catalog": checkpoint.Catalog, "ocr": checkpoint.OCR, "numbered": checkpoint.Numbered,
		"artwork":       checkpoint.Artwork,
		"artworkStatus": checkpoint.ArtworkStatus,
		"artworkFusion": checkpoint.ArtworkFusion,
		"automaticAcceptance": a.analysisAcceptanceReport(
			r.Context(),
			book.ID,
			book.PageCount,
			job.Status,
			checkpoint,
		),
		"collectionArtworkEnabled": collectionArtworkRecoveryEnabled() &&
			artworkRecognitionEnabled(),
		"collectionArtworkRecovery": checkpoint.CollectionArtworkRecovery,
		"collectionArtworkResults":  checkpoint.CollectionArtworkResults,
		"notice":                    "Visual and OCR results are proposals only. Issue identity and story boundaries are not verified."})
}

// RunOmnibusAnalysis services requested and optional automatically discovered jobs. It shares
// the native archive cache and background exclusion gate.
func (a *API) RunOmnibusAnalysis(ctx context.Context) {
	var discovery omnibusDiscoveryState
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if activity.Reader.Busy() || !activity.Background.TryBeginMetadata() {
				continue
			}
			a.discoverOmnibusJobs(ctx, &discovery)
			a.runOmnibusSlice(ctx)
			activity.Background.EndMetadata()
		}
	}
}
func (a *API) runOmnibusSlice(ctx context.Context) {
	job, err := database.ClaimOmnibusAnalysis(ctx, a.db)
	if err != nil {
		return
	}
	status := "failed"
	result := analysisCheckpoint{}
	proposals := omnibus.Selection{Candidates: []omnibus.Candidate{}}
	defer func() {
		checkpoint, err := json.Marshal(result)
		if err != nil {
			log.Print("Hermes omnibus checkpoint serialization failed")
			return
		}
		encoded, err := json.Marshal(proposals)
		if err != nil {
			log.Print("Hermes omnibus proposal serialization failed")
			return
		}
		publish, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := database.PublishOmnibusAnalysis(
			publish, a.db, job, status, checkpoint, encoded,
		); err != nil {
			log.Print("Hermes omnibus checkpoint publication failed; lease recovery required")
		}
	}()
	book, err := database.GetBook(a.db, job.BookID)
	if err != nil || job.Version != omnibus.DetectorVersion || job.Fingerprint != a.analysisFingerprint(book) {
		return
	}
	var kind string
	if a.db.QueryRowContext(ctx, `SELECT l.type FROM libraries l JOIN books b ON b.library_id=l.id WHERE b.id=?`, book.ID).Scan(&kind) != nil || kind != "comics" {
		return
	}
	source, err := librarysecurity.AuthorizeArchive(a.db, book)
	if err != nil {
		return
	}
	if err = librarysecurity.ValidateArchiveSource(source.Path, book.Modified, book.Size); err != nil {
		return
	}
	if err = json.Unmarshal(job.Checkpoint, &result); err != nil {
		return
	}
	if result.Catalog == nil {
		result.Catalog = a.analysisCatalog(ctx, book.ID)
	}
	reader, release, err := a.cache.AcquireAuthorized(
		book.ID, archive.AuthorizedSource{
			Path:      source.Path,
			RootPath:  source.RootPath,
			LibraryID: source.LibraryID,
		},
		book.Size, book.Modified,
	)
	if err != nil {
		return
	}
	defer release()
	if book.PageCount > 0 && reader.PageCount() != book.PageCount {
		return
	}
	started := time.Now()
	result.ScanResult, err = omnibus.ScanAdaptive(ctx, reader, result.ScanResult, func() bool { return activity.Reader.Busy() || time.Since(started) > 2*time.Second })
	// Validate again before a checkpoint or proposals become visible.
	if current, e := librarysecurity.AuthorizeArchive(a.db, book); e != nil || current.Path != source.Path {
		return
	}
	if librarysecurity.ValidateArchiveSource(source.Path, book.Modified, book.Size) != nil {
		return
	}
	if errors.Is(err, omnibus.ErrDeferred) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		status = "pending"
		return
	}
	if err != nil {
		return
	}
	if result.Selection == nil {
		selection := omnibus.Select(result.Features)
		selection.CatalogStatus = result.Catalog.Status
		selection.CatalogIssueLinks = result.Catalog.IssueLinks
		selection.CatalogStoryLinks = result.Catalog.StoryLinks
		selection.CatalogCoverOnlyLinks = result.Catalog.CoverOnlyLinks
		selection.CatalogUnspecifiedLinks = result.Catalog.UnspecifiedLinks
		result.Selection = &selection
	}
	if result.OCR == nil {
		result.OCR = &omnibus.OCRState{Version: omnibus.OCRVersion, Status: "pending"}
	}
	remaining := 2*time.Second - time.Since(started)

	if remaining <= 0 || activity.Reader.Busy() {
		status = "pending"
		return
	}

	result.OCR, err = omnibus.ScanOCR(
		ctx, reader, result.OCR,
		result.Selection.Candidates, a.ocr,
		func() bool { return activity.Reader.Busy() },
		remaining,
	)

	// Revalidate the authorized source after OCR.
	if current, e := librarysecurity.AuthorizeArchive(a.db, book); e != nil || current.Path != source.Path {
		result = analysisCheckpoint{}
		return
	}

	if librarysecurity.ValidateArchiveSource(source.Path, book.Modified, book.Size) != nil {
		result = analysisCheckpoint{}
		return
	}
	if errors.Is(err, omnibus.ErrDeferred) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		status = "pending"
		return
	}
	if err != nil {
		return
	}
	if result.OCR.Status != "complete" && result.OCR.Status != "partial" && result.OCR.Status != "unavailable" {
		status = "pending"
		return
	}
	if numberedRecognitionEnabled() &&
		a.ocr != nil &&
		result.Catalog != nil &&
		omnibus.NumberedCollectionEligible(result.Catalog.References) {

		remaining := 2*time.Second - time.Since(started)

		if remaining <= 0 || activity.Reader.Busy() {
			status = "pending"
			return
		}

		result.Numbered, err = omnibus.ScanNumberedRecognition(
			ctx,
			reader,
			result.Numbered,
			result.Selection.Candidates,
			result.Catalog.References,
			a.ocr,
			func() bool {
				return activity.Reader.Busy()
			},
			remaining,
		)

		// Revalidate source before publishing recognition progress.
		if current, e := librarysecurity.AuthorizeArchive(a.db, book); e != nil || current.Path != source.Path {
			result = analysisCheckpoint{}
			return
		}

		if librarysecurity.ValidateArchiveSource(
			source.Path, book.Modified, book.Size,
		) != nil {
			result = analysisCheckpoint{}
			return
		}

		if errors.Is(err, omnibus.ErrDeferred) ||
			errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			status = "pending"
			return
		}

		if err != nil {
			return
		}

		switch result.Numbered.Status {
		case "complete", "partial", "unavailable":
		default:
			status = "pending"
			return
		}
	}

	if artworkRecognitionEnabled() {
		refs, fingerprint, manifestErr :=
			a.analysisArtworkReferences(book)

		if a.analysisFingerprint(book) != job.Fingerprint {
			result = analysisCheckpoint{}
			return
		}

		if manifestErr != nil || len(refs) == 0 {
			result.Artwork = nil
			result.ArtworkReferences = nil
			result.ArtworkFusion = nil
			result.ArtworkStatus = fingerprint
		} else {
			remaining := 2*time.Second - time.Since(started)

			if remaining <= 0 || activity.Reader.Busy() {
				status = "pending"
				return
			}

			if result.Artwork == nil {
				result.Artwork, err =
					omnibus.NewArtworkRecognitionState(refs)

				if err != nil {
					return
				}
			}

			result.ArtworkReferences = refs
			result.ArtworkStatus = "processing"

			err = omnibus.ScanArtworkRecognition(
				ctx,
				result.Artwork,
				result.Selection.Candidates,
				refs,
				omnibus.NewArchiveArtworkLoader(reader),
				func() bool {
					return activity.Reader.Busy()
				},
				remaining,
			)

			if current, e := librarysecurity.AuthorizeArchive(
				a.db, book,
			); e != nil || current.Path != source.Path {
				result = analysisCheckpoint{}
				return
			}

			if librarysecurity.ValidateArchiveSource(
				source.Path, book.Modified, book.Size,
			) != nil ||
				a.analysisFingerprint(book) != job.Fingerprint {
				result = analysisCheckpoint{}
				return
			}

			result.ArtworkStatus = result.Artwork.Status

			if errors.Is(err, omnibus.ErrDeferred) ||
				errors.Is(err, context.Canceled) ||
				errors.Is(err, context.DeadlineExceeded) {
				status = "pending"
				return
			}

			if err != nil {
				return
			}

			if result.Artwork.Status != "complete" &&
				result.Artwork.Status != "partial" {
				status = "pending"
				return
			}
		}
	}

	proposals = omnibus.FuseOCR(*result.Selection, result.OCR)
	if result.Catalog != nil {
		proposals = omnibus.FuseIssueEvidence(proposals, result.Catalog.References)
	}
	if result.Numbered != nil &&
		result.Catalog != nil &&
		numberedRecognitionEnabled() {

		numbered := omnibus.NumberedIssueProposals(
			result.Numbered,
			result.Catalog.References,
		)

		proposals = omnibus.MergeNumberedEvidence(
			proposals, numbered,
		)
	}

	if result.Artwork != nil &&
		len(result.ArtworkReferences) > 0 &&
		artworkRecognitionEnabled() {

		pages := make([]int, 0, len(proposals.Candidates))

		for _, candidate := range proposals.Candidates {
			pages = append(pages, candidate.Page)
		}

		result.ArtworkFusion, err = omnibus.FuseArtworkAndOCR(
			pages,
			result.Artwork.Observations,
			proposals.IssueProposals,
			result.ArtworkReferences,
		)

		if err != nil {
			return
		}
	}

	// Experimental collection-aware artwork recovery.
	// Recovery evidence never creates verified boundaries.
	if collectionArtworkRecoveryEnabled() &&
		artworkRecognitionEnabled() &&
		result.Catalog != nil &&
		result.Artwork != nil &&
		len(result.ArtworkReferences) > 0 {

		tasks := omnibus.PlanCollectionArtworkTasks(
			result.Catalog.References,
			result.ArtworkReferences,
			result.ArtworkFusion,
		)

		if len(tasks) == 0 {
			result.CollectionArtworkRecovery = nil
			result.CollectionArtworkResults = nil
		} else {
			if err = omnibus.ValidateCollectionArtworkPageCount(
				tasks, reader.PageCount(),
			); err != nil {
				return
			}

			recoveryFingerprint, fingerprintErr :=
				omnibus.CollectionArtworkFingerprint(
					job.Fingerprint,
					result.ArtworkReferences,
					result.Catalog.References,
					tasks,
				)

			if fingerprintErr != nil {
				return
			}

			if result.CollectionArtworkRecovery == nil ||
				result.CollectionArtworkRecovery.Validate(
					recoveryFingerprint, tasks,
				) != nil {

				result.CollectionArtworkRecovery, err =
					omnibus.NewCollectionArtworkState(
						recoveryFingerprint, tasks,
					)

				result.CollectionArtworkResults = nil

				if err != nil {
					return
				}
			}

			recoveryErr := omnibus.ScanCollectionArtwork(
				ctx,
				result.CollectionArtworkRecovery,
				recoveryFingerprint,
				tasks,
				result.ArtworkReferences,
				omnibus.NewArchiveArtworkLoader(reader),
				func() bool {
					return activity.Reader.Busy()
				},
				2*time.Second-time.Since(started),
			)

			// Validate archive authorization before persisting
			// partial or completed recovery observations.
			if current, e := librarysecurity.AuthorizeArchive(
				a.db, book,
			); e != nil || current.Path != source.Path {
				result = analysisCheckpoint{}
				return
			}

			if librarysecurity.ValidateArchiveSource(
				source.Path, book.Modified, book.Size,
			) != nil ||
				a.analysisFingerprint(book) != job.Fingerprint {
				result = analysisCheckpoint{}
				return
			}

			if errors.Is(recoveryErr, omnibus.ErrDeferred) ||
				errors.Is(recoveryErr, context.Canceled) ||
				errors.Is(recoveryErr, context.DeadlineExceeded) {
				status = "pending"
				return
			}

			if recoveryErr != nil {
				return
			}

			result.CollectionArtworkResults =
				omnibus.CollectionArtworkReviewResults(
					result.CollectionArtworkRecovery,
				)
		}
	} else {
		result.CollectionArtworkRecovery = nil
		result.CollectionArtworkResults = nil
	}

	if current, e := librarysecurity.AuthorizeArchive(
		a.db, book,
	); e != nil || current.Path != source.Path {
		result = analysisCheckpoint{}
		return
	}

	if librarysecurity.ValidateArchiveSource(
		source.Path, book.Modified, book.Size,
	) != nil ||
		a.analysisFingerprint(book) != job.Fingerprint {
		result = analysisCheckpoint{}
		return
	}

	result.Selection = &proposals
	// Completed jobs retain compact proposals and coverage, not per-page buffers.
	result.Features = nil
	status = "complete"
}

// Numbered recognition remains opt-in until independent
// accuracy and resource validation are complete.
func numberedRecognitionEnabled() bool {
	return os.Getenv("HERMES_OMNIBUS_NUMBERED") == "1"
}

func collectionArtworkRecoveryEnabled() bool {
	return os.Getenv("HERMES_OMNIBUS_COLLECTION_RECOVERY") == "1"
}
