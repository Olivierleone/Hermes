package coverqueue

import (
	"database/sql"

	"hermes/internal/database"
	"hermes/internal/thumbnail"
)

// VisibleCoverState represents the current availability
// of a cover requested during library browsing.
type VisibleCoverState struct {
	Status string `json:"status"`
}

// RequestVisibleCover checks the disk cache and prioritizes
// missing artwork through the persistent generation queue.
//
// Does not wait for active cover generation to finish.
func RequestVisibleCover(
	db *sql.DB,
	book database.BookRecord,
) (VisibleCoverState, error) {
	destination := thumbnail.CoverPath(
		book.ID,
		book.Modified,
		book.Size,
	)

	if thumbnail.CoverExists(destination) {
		return VisibleCoverState{Status: "ready"}, nil
	}

	// Promote existing pending jobs or schedule missing artwork.
	_, err := database.ReconcileMissingCover(
		db,
		book.ID,
		book.Modified,
		book.Size,
		VisiblePriority,
	)

	if err != nil {
		return VisibleCoverState{}, err
	}

	job, err := database.GetCoverJobStatus(
		db,
		book.ID,
		book.Modified,
		book.Size,
	)

	if err != nil {
		return VisibleCoverState{}, err
	}

	// A worker may have completed generation while the
	// persistent job was being inspected.
	if thumbnail.CoverExists(destination) {
		return VisibleCoverState{Status: "ready"}, nil
	}

	return VisibleCoverState{Status: job.Status}, nil
}
