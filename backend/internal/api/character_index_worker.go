package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"hermes/internal/activity"
	"hermes/internal/characterartwork"
	"hermes/internal/characterindex"
	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/omnibus"
)

// RunCharacterIndex owns the character background
// services until server cancellation.
func (a *API) RunCharacterIndex(
	ctx context.Context,
	dbPath string,
) {
	if os.Getenv("HERMES_CHARACTER_INDEX") != "1" {
		return
	}

	directory := filepath.Join(
		filepath.Dir(dbPath),
		"character-artwork",
		filepath.Base(dbPath),
	)

	cache, err := characterartwork.New(directory)

	if err != nil {
		log.Println("Character artwork initialization failed")
		return
	}

	defer cache.Close()

	service, err := characterindex.New(
		ctx, a.db, activity.Reader.Busy,
	)

	if err != nil {
		log.Println("Character index initialization failed")
		return
	}

	artwork, err := characterartwork.NewWorker(
		ctx,
		characterartwork.NewService(a.db, cache),
		characterartwork.WorkerConfig{
			BatchSize:  1,
			ReaderBusy: activity.Reader.Busy,
		},
	)

	if err != nil {
		log.Println("Character artwork worker initialization failed")
		return
	}

	store, err := characterindex.NewDiscoveryStore(
		ctx, a.db,
	)

	if err != nil {
		log.Println("Character discovery initialization failed")
		return
	}

	log.Println("Experimental automatic character indexing enabled")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	cursor := ""
	var artworkCursor int64

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		if activity.Reader.Busy() {
			continue
		}

		if !activity.Background.TryBeginMetadata() {
			continue
		}

		func() {
			defer activity.Background.EndMetadata()

			if ctx.Err() != nil || activity.Reader.Busy() {
				return
			}

			settings, configured, err :=
				a.metronRuntime.snapshot(ctx, a.db)

			if err != nil ||
				!settings.Enabled ||
				!configured {
				return
			}

			deadline := time.Now().Add(5 * time.Second)

			for inspected := 0; inspected < 32; inspected++ {
				if ctx.Err() != nil ||
					activity.Reader.Busy() ||
					time.Now().After(deadline) {
					break
				}

				previousCursor := cursor

				err := a.characterIndexStep(
					ctx, service, store, &cursor,
				)

				if err != nil {
					if ctx.Err() == nil &&
						!errors.Is(err, characterindex.ErrReaderActive) {
						log.Println("Character ingestion deferred")
					}

					break
				}

				if cursor == "" ||
					cursor == previousCursor {
					break
				}
			}

			if ctx.Err() != nil || activity.Reader.Busy() {
				return
			}

			result, err := artwork.RunBatch(ctx)

			if err != nil {
				if ctx.Err() == nil {
					log.Println("Character artwork batch deferred")
				}

				return
			}

			if result.Processed > 0 {
				log.Printf(
					"Character artwork: downloaded=%d cached=%d failed=%d",
					result.Downloaded,
					result.CacheHits,
					result.Failed,
				)
			}

			if result.Processed == 0 &&
				!result.BudgetReached &&
				!activity.Reader.Busy() {

				next, repaired, err :=
					artwork.ReconcileMissing(
						ctx, artworkCursor, 1,
					)

				if err == nil {
					if next == artworkCursor {
						artworkCursor = 0
					} else {
						artworkCursor = next
					}

					if repaired > 0 {
						log.Printf(
							"Character artwork repaired: %d",
							repaired,
						)
					}
				}
			}
		}()
	}
}

// characterIndexStep imports at most one unresolved issue
// from an existing validated omnibus reference cache.
//
// It deliberately does not infer issue identities from
// filenames or create new collection resolutions.
func (a *API) characterIndexStep(
	ctx context.Context,
	service *characterindex.Service,
	store *characterindex.DiscoveryStore,
	cursor *string,
) error {
	var id string

	err := a.db.QueryRowContext(ctx, `
        SELECT b.id
        FROM books b
        JOIN libraries l ON l.id=b.library_id
        WHERE b.available=1
          AND l.type='comics'
          AND lower(b.format) IN ('cbz','cbr')
          AND b.id>?
        ORDER BY b.id
        LIMIT 1
    `, *cursor).Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		*cursor = ""
		return nil
	}

	if err != nil {
		return err
	}

	*cursor = id

	book, err := database.GetBook(a.db, id)

	if err != nil {
		return err
	}

	source, supported, err :=
		a.characterDiscoverySource(ctx, book)

	if err != nil {
		return err
	}

	if !supported {
		return a.invalidateUnsupportedCharacterSource(
			ctx, id,
		)
	}

	if _, err := store.Sync(ctx, source); err != nil {
		return err
	}

	job, err := store.Load(ctx, id)

	if err != nil {
		return err
	}

	if activity.Reader.Busy() {
		return characterindex.ErrReaderActive
	}

	reopened, err := store.ReopenLegacyIdentityJob(
		ctx, job, source,
	)
	if err != nil {
		return err
	}

	if reopened {
		job, err = store.Load(ctx, id)
		if err != nil {
			return err
		}
	}

	if !job.Due(time.Now()) {
		return nil
	}

	if activity.Reader.Busy() {
		return characterindex.ErrReaderActive
	}

	authorized, err := librarysecurity.AuthorizeArchive(
		a.db, book,
	)

	if err != nil {
		return err
	}

	if err := librarysecurity.ValidateArchiveSource(
		authorized.Path, book.Modified, book.Size,
	); err != nil {
		return err
	}

	provider, err := a.metronRuntime.provider(
		ctx, a.db,
	)

	if err != nil {
		return err
	}

	workCtx, cancel := context.WithTimeout(
		ctx, 45*time.Second,
	)

	defer cancel()

	fail := func(cause error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if activity.Reader.Busy() ||
			errors.Is(
				cause, characterindex.ErrReaderActive,
			) {
			return characterindex.ErrReaderActive
		}

		if err := store.Fail(
			ctx, job, time.Now(),
		); err != nil {
			return err
		}

		return cause
	}

	if len(job.IssueIDs) == 0 {
		var refs []omnibus.MetronSeriesReference

		if activity.Reader.Busy() {
			return characterindex.ErrReaderActive
		}

		// Character identities must come from strict
		// metadata resolution, not artwork fallback matches.
		if len(source.References) == 1 {
			ref, err := provider.ResolveIssueIdentity(
				workCtx, source.References[0],
			)
			if err != nil {
				return fail(err)
			}

			refs = []omnibus.MetronSeriesReference{ref}
		} else {
			resolved, err := provider.ResolveCollectionIdentities(
				workCtx, source.References,
			)
			if err != nil {
				return fail(err)
			}

			refs = resolved
		}

		if len(refs) == 0 {
			return fail(errors.New(
				"empty character issue resolution",
			))
		}

		if err := a.revalidateCharacterSource(
			workCtx, book, job.Fingerprint,
		); err != nil {
			return err
		}

		if activity.Reader.Busy() {
			return characterindex.ErrReaderActive
		}

		// Standalone metadata may legitimately lack
		// a GCD identity. Preserve provider-only indexing
		// without inventing a catalog association.
		if len(source.References) == 1 &&
			source.References[0].GCDID == "" {

			original := source.References[0]

			if original.CollectionRole == "cover_only" ||
				original.VariantOfID != "" ||
				len(refs) != 1 ||
				refs[0].MetronID < 1 ||
				refs[0].SeriesID < 1 ||
				refs[0].Source != "metron" {
				return fail(errors.New(
					"invalid standalone character identity",
				))
			}

			if err := store.SaveResolved(
				workCtx, job, []int{refs[0].MetronID},
			); err != nil {
				return err
			}
		} else {
			// Validate the complete eligible issue set.
			// Cover-only and variant entries are excluded.
			if _, err := characterindex.BuildIssueIdentities(
				source.References, refs,
			); err != nil {
				return fail(err)
			}

			if err := store.SaveResolvedIdentities(
				workCtx, job, source, refs,
			); err != nil {
				return err
			}
		}

		log.Printf(
			"Character discovery: resolved %d issues",
			len(refs),
		)

		// Character ingestion continues on later passes.
		return nil
	}

	for _, issueID := range job.IssueIDs {
		if workCtx.Err() != nil {
			return workCtx.Err()
		}

		if activity.Reader.Busy() {
			return characterindex.ErrReaderActive
		}

		var completed int

		err := a.db.QueryRowContext(workCtx, `
            SELECT COUNT(*)
            FROM character_index_completed
            WHERE book_id=?
              AND issue_id=?
              AND source_modified=?
              AND source_size=?
              AND index_version=?
        `,
			id, issueID,
			book.Modified, book.Size,
			characterindex.IndexVersion,
		).Scan(&completed)

		if err != nil {
			return err
		}

		if completed > 0 {
			continue
		}

		if err := a.revalidateCharacterSource(
			workCtx, book, job.Fingerprint,
		); err != nil {
			return err
		}

		result, err := service.ImportIssue(
			workCtx, provider, id, issueID,
			book.Modified, book.Size,
		)

		if err != nil {
			return fail(err)
		}

		// Check for metadata changes during provider
		// requests. Invalidate an obsolete snapshot.
		if err := a.revalidateCharacterSource(
			ctx, book, job.Fingerprint,
		); err != nil {
			current, currentErr :=
				database.GetBook(a.db, id)

			if currentErr == nil {
				latest, supported, readErr :=
					a.characterDiscoverySource(
						ctx, current,
					)

				if readErr == nil {
					if supported {
						_, syncErr := store.Sync(ctx, latest)

						if syncErr != nil {
							return syncErr
						}
					} else {
						if invalidateErr :=
							a.invalidateUnsupportedCharacterSource(
								ctx, id,
							); invalidateErr != nil {
							return invalidateErr
						}
					}
				}
			}

			return err
		}

		// A successful issue resets transient failures
		// without losing the resolved issue identities.
		_, err = a.db.ExecContext(ctx, `
            UPDATE character_discovery_jobs
            SET status='resolved',
                attempts=0,
                next_attempt_at=0,
                updated_at=unixepoch()
            WHERE book_id=?
              AND fingerprint=?
              AND resolver_version=?
        `,
			id, job.Fingerprint,
			characterindex.DiscoveryVersion,
		)

		if err != nil {
			return err
		}

		log.Printf(
			"Character issue import: issue=%d characters=%d references=%d",
			issueID,
			result.Characters,
			result.References,
		)

		// Process at most one issue per pass.
		return nil
	}

	if err := a.revalidateCharacterSource(
		ctx, book, job.Fingerprint,
	); err != nil {
		return err
	}

	return store.Complete(ctx, job)
}

// characterDiscoverySource uses existing local metadata
// instead of guessing identities from archive filenames.
func (a *API) characterDiscoverySource(
	ctx context.Context,
	book database.BookRecord,
) (characterindex.DiscoverySource, bool, error) {
	source := characterindex.DiscoverySource{
		BookID:   book.ID,
		Modified: book.Modified,
		Size:     book.Size,
	}

	var collected int

	err := a.db.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM collected_editions
        WHERE book_id=?
    `, book.ID).Scan(&collected)

	if err != nil {
		return source, false, err
	}

	if collected > 0 {
		collection, err :=
			a.readArtworkCollection(ctx, book)

		if err != nil {
			return source, false, err
		}

		source.References = collection.References

		return source, true, nil
	}

	candidate, err :=
		database.LoadComicMatchCandidate(
			a.db, book.ID,
		)

	if errors.Is(err, sql.ErrNoRows) {
		return source, false, nil
	}

	if err != nil {
		return source, false, err
	}

	if candidate.NumberKind != "issue" ||
		candidate.Series == "" ||
		candidate.Number == "" ||
		candidate.Publisher == "" ||
		candidate.StartYear == nil ||
		candidate.RunVolume == nil ||
		*candidate.StartYear < 1800 ||
		*candidate.StartYear > 2199 ||
		*candidate.RunVolume < 1 {

		return source, false, nil
	}

	source.References = []omnibus.IssueReference{
		{
			Series:          candidate.Series,
			Number:          candidate.Number,
			NumberKind:      candidate.NumberKind,
			Publisher:       candidate.Publisher,
			PublicationYear: candidate.PublicationYear,
			StartYear:       candidate.StartYear,
			RunVolume:       candidate.RunVolume,
		},
	}

	return source, true, nil
}
func (a *API) revalidateCharacterSource(
	ctx context.Context,
	original database.BookRecord,
	fingerprint string,
) error {
	current, err := database.GetBook(
		a.db, original.ID,
	)

	if err != nil {
		return err
	}

	if current.Modified != original.Modified ||
		current.Size != original.Size ||
		current.Path != original.Path {
		return errors.New("character archive changed")
	}

	authorized, err :=
		librarysecurity.AuthorizeArchive(
			a.db, current,
		)

	if err != nil {
		return err
	}

	if err := librarysecurity.ValidateArchiveSource(
		authorized.Path,
		current.Modified,
		current.Size,
	); err != nil {
		return err
	}

	source, supported, err :=
		a.characterDiscoverySource(ctx, current)

	if err != nil {
		return err
	}

	if !supported {
		return errors.New(
			"character source no longer supported",
		)
	}

	actual, err :=
		characterindex.DiscoveryFingerprint(source)

	if err != nil {
		return err
	}

	if actual != fingerprint {
		return errors.New(
			"character metadata changed",
		)
	}

	return nil
}

func (a *API) invalidateUnsupportedCharacterSource(
	ctx context.Context,
	bookID string,
) error {
	tx, err := a.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	statements := []string{
		`DELETE FROM character_issue_appearances
         WHERE book_id=? AND source='metron'`,

		`DELETE FROM character_index_completed
         WHERE book_id=?`,

		`DELETE FROM character_discovery_jobs
         WHERE book_id=?`,
	}

	for _, statement := range statements {
		if _, err := tx.ExecContext(
			ctx, statement, bookID,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}
