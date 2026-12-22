package api

import (
	"log"
	"net/http"
	"strconv"

	"hermes/internal/activity"
	"hermes/internal/archive"
	"hermes/internal/librarysecurity"
	"hermes/internal/metadata"
)

var showcaseOCRSlots = make(chan struct{}, 1)
var showcaseVisualCache showcaseDetectionCache

type showcaseCandidatesResponse struct {
	SourceModified  string                       `json:"sourceModified"`
	SourceSize      int64                        `json:"sourceSize"`
	PageCount       int                          `json:"pageCount"`
	ComicInfoStatus string                       `json:"comicInfoStatus"`
	Candidates      []metadata.ShowcaseCandidate `json:"candidates"`
}

func (a *API) getShowcaseCandidates(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	source, err := librarysecurity.AuthorizeArchive(a.db, book)
	if err != nil {
		writeError(w, 403, "Archive unavailable")
		return
	}

	if !acquireArtworkSlot(r) {
		return
	}

	defer func() {
		<-artworkSourceSlots
	}()

	reader, err := archive.OpenAuthorized(
		archive.AuthorizedSource{
			Path:      source.Path,
			RootPath:  source.RootPath,
			LibraryID: source.LibraryID,
		},
		book.Size,
		book.Modified,
	)

	if err != nil {
		log.Printf("Open showcase candidates: %v", err)
		writeError(w, 409, "Unable to open current archive")
		return
	}

	defer reader.Close()

	ctx := r.Context()

	filenames, err := metadata.DetectShowcaseFilenameCandidates(
		ctx, reader,
	)

	if err != nil {
		if ctx.Err() == nil {
			writeError(w, 422, "Unable to inspect archive filenames")
		}
		return
	}

	response := showcaseCandidatesResponse{
		SourceModified:  strconv.FormatInt(book.Modified, 10),
		SourceSize:      book.Size,
		PageCount:       reader.PageCount(),
		ComicInfoStatus: "unsupported_order_verification",
	}

	var comicInfo []metadata.ShowcaseCandidate

	if archive.IsCBZ(reader) {
		response.ComicInfoStatus = "unavailable"

		data, readErr := archive.ReadOpenedComicInfo(reader)

		if readErr == nil {
			order, orderErr := archive.VerifyOpenedPageOrder(
				ctx, reader,
			)

			switch {
			case orderErr != nil:
				response.ComicInfoStatus = "verification_failed"

			case !order.Matches:
				response.ComicInfoStatus = order.Reason

			default:
				comicInfo, err = metadata.DetectShowcaseComicInfoCandidates(
					ctx, data, reader, order,
				)

				if err != nil {
					response.ComicInfoStatus = "invalid_metadata"
					comicInfo = nil
				} else {
					response.ComicInfoStatus = "verified"
				}
			}
		}
	}

	if ctx.Err() != nil {
		return
	}

	var visual []metadata.ShowcaseCandidate
	var detected *metadata.ShowcaseCandidate

	cacheKey := showcaseDetectionKey{
		BookID:   book.ID,
		Modified: book.Modified,
		Size:     book.Size,
	}

	if r.URL.Query().Get("visual") == "1" {

		hasBack := false

		for _, group := range [][]metadata.ShowcaseCandidate{
			comicInfo, filenames,
		} {
			for _, candidate := range group {
				if candidate.Surface == "back" ||
					candidate.Surface == "wraparound" {
					hasBack = true
				}
			}
		}

		if cached, ok := showcaseVisualCache.get(cacheKey); !hasBack && ok {
			if cached.SourcePage == reader.PageCount() {
				visual = append(visual, cached)
				hasBack = true
			}
		}

		if !hasBack && a.ocr != nil && !activity.Reader.Busy() {
			select {
			case showcaseOCRSlots <- struct{}{}:
				func() {
					defer func() { <-showcaseOCRSlots }()

					if activity.Reader.Busy() || ctx.Err() != nil {
						return
					}

					candidate, visualErr := metadata.DetectShowcaseOCRBack(
						ctx, reader, a.ocr,
					)

					if visualErr != nil {
						if ctx.Err() == nil {
							log.Printf("Showcase visual detection: %v", visualErr)
						}
						return
					}

					if candidate != nil {
						visual = append(visual, *candidate)
						detected = candidate
					}
				}()
			default:
				// Another showcase OCR operation is active.
			}
		}
	}

	if ctx.Err() != nil {
		return
	}

	response.Candidates = metadata.MergeShowcaseCandidates(
		comicInfo,
		filenames,
		visual,
	)

	current, err := librarysecurity.AuthorizeArchive(a.db, book)

	if err != nil ||
		current.Path != source.Path ||
		current.RootPath != source.RootPath ||
		current.LibraryID != source.LibraryID {
		writeError(w, 409, "Archive authorization changed")
		return
	}

	if err := archive.ValidateCachedIdentity(reader); err != nil {
		writeError(w, 409, "Archive source changed")
		return
	}

	if ctx.Err() != nil {
		return
	}

	if detected != nil {
		showcaseVisualCache.put(cacheKey, *detected)
	}

	writeJSON(w, 200, response)
}
