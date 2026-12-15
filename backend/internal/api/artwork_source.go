package api

import (
	"fmt"

	"hermes/internal/archive"
	"hermes/internal/database"
	"hermes/internal/librarysecurity"
	"hermes/internal/thumbnail"
)

// artworkSourceSlots bounds concurrent manual artwork
// extraction to protect server memory and disk throughput.
var artworkSourceSlots = make(chan struct{}, 2)

// loadArchiveArtwork retrieves a selected full-resolution
// page from an authorized, unchanged source archive.
//
// Page numbers are one-based. Source archives remain read-only.
func (a *API) loadArchiveArtwork(
	book database.BookRecord,
	page int,
) (thumbnail.ArtworkSource, error) {
	if page < 1 {
		return thumbnail.ArtworkSource{}, fmt.Errorf("invalid source page")
	}

	authorized, err := librarysecurity.AuthorizeArchive(
		a.db, book,
	)

	if err != nil {
		return thumbnail.ArtworkSource{}, err
	}

	if err := librarysecurity.ValidateArchiveSource(
		authorized.Path, book.Modified, book.Size,
	); err != nil {
		return thumbnail.ArtworkSource{}, err
	}

	reader, err := archive.OpenAuthorized(
		archive.AuthorizedSource{
			Path:      authorized.Path,
			RootPath:  authorized.RootPath,
			LibraryID: authorized.LibraryID,
		},
		book.Size, book.Modified,
	)
	if err != nil {
		return thumbnail.ArtworkSource{}, err
	}

	defer reader.Close()

	if page > reader.PageCount() {
		return thumbnail.ArtworkSource{}, fmt.Errorf("source page exceeds book length")
	}

	stream, err := reader.OpenPage(page - 1)
	if err != nil {
		return thumbnail.ArtworkSource{}, err
	}

	defer stream.Close()

	source, err := thumbnail.ReadArtworkSource(stream)
	if err != nil {
		return thumbnail.ArtworkSource{}, err
	}

	// Confirm the source is still authorized after extraction.
	current, err := librarysecurity.AuthorizeArchive(
		a.db, book,
	)

	if err != nil {
		return thumbnail.ArtworkSource{}, err
	}

	if current.Path != authorized.Path {
		return thumbnail.ArtworkSource{}, fmt.Errorf("artwork source changed")
	}

	if err := librarysecurity.ValidateArchiveSource(
		current.Path, book.Modified, book.Size,
	); err != nil {
		return thumbnail.ArtworkSource{}, err
	}

	return source, nil
}
