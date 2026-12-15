package api

import (
	"net/http"
	"strings"

	"hermes/internal/activity"
)

// Only one speculative preparation may run at a time.
var archivePrepareSlot = make(chan struct{}, 1)

// Small archives already open quickly and do not require
// speculative indexing.
const minimumPrepareSize int64 = 256 * 1024 * 1024

// prepareArchive prepares a large CBR index without opening
// image streams or modifying reading progress.
//
// Preparation is opportunistic. Interactive readers can
// share the same pending cache acquisition.
func (a *API) prepareArchive(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	if r.Context().Err() != nil {
		return
	}

	book, ok := a.findBook(w, r, r.PathValue("id"))
	if !ok {
		return
	}

	if !strings.EqualFold(book.Format, "cbr") ||
		book.Size < minimumPrepareSize {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	authorizedPath, authorized :=
		a.authorizeReaderArchive(w, book)

	if !authorized {
		return
	}

	// Do not queue speculative requests.
	select {
	case archivePrepareSlot <- struct{}{}:
		defer func() { <-archivePrepareSlot }()
	default:
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Existing interactive activity takes priority.
	if activity.Reader.Busy() ||
		r.Context().Err() != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Avoid competing with existing background archive work.
	if !activity.Background.TryBeginMetadata() {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	defer activity.Background.EndMetadata()

	// The existing reader tracker also prevents additional
	// background work from starting during preparation.
	finish := activity.Reader.Begin()
	defer finish()

	_, release, err := a.cache.AcquireAuthorized(
		book.ID,
		authorizedPath,
		book.Size,
		book.Modified,
	)

	if err != nil {
		// Speculative preparation failures must not prevent
		// the normal reader from trying again.
		w.WriteHeader(http.StatusNoContent)
		return
	}

	release()

	w.WriteHeader(http.StatusNoContent)
}
