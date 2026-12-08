package database

import (
	"database/sql"
	"fmt"
	"hermes/internal/scanner"
	"path/filepath"
	"sync"
	"time"
)

// scanMutex prevents concurrent scans from applying stale
// filesystem snapshots to the database within this process.
var scanMutex sync.Mutex

// LibraryScanResult contains synchronization statistics and
// timing information for a completed library scan.
type LibraryScanResult struct {
	LibraryID   string `json:"libraryId"`
	LibraryName string `json:"libraryName"`
	SyncResult
	DiscoveryMS int64 `json:"discoveryMs"`
	SyncMS      int64 `json:"syncMs"`
	DurationMS  int64 `json:"durationMs"`
}

// ScanRegisteredLibrary discovers and synchronizes books using
// the registered library root.
//
// The directory is validated before scanning. Empty scans,
// changed canonical roots and filesystem errors are rejected.
//
// Only the selected library is synchronized. Source archives
// are never modified or deleted.
func ScanRegisteredLibrary(
	db *sql.DB,
	libraryID string,
) (LibraryScanResult, error) {
	scanMutex.Lock()
	defer scanMutex.Unlock()

	start := time.Now()

	result := LibraryScanResult{
		LibraryID: libraryID,
	}

	library, err := GetLibrary(db, libraryID)
	if err != nil {
		return result, fmt.Errorf("library lookup: %w", err)
	}

	result.LibraryName = library.Name

	if library.RootPath == "" {
		return result, fmt.Errorf(
			"library root has not been configured",
		)
	}

	root, err := normalizeLibraryRoot(library.RootPath)
	if err != nil {
		return result, fmt.Errorf(
			"library root unavailable: %w", err,
		)
	}

	if root != filepath.Clean(library.RootPath) {
		return result, fmt.Errorf(
			"library root has changed its canonical location",
		)
	}

	discoveryStart := time.Now()

	books, err := scanner.ScanLibrary(libraryID, root)

	result.DiscoveryMS = time.Since(
		discoveryStart,
	).Milliseconds()

	if err != nil {
		return result, fmt.Errorf("library discovery: %w", err)
	}

	if len(books) == 0 {
		return result, fmt.Errorf(
			"empty library scan rejected for safety",
		)
	}

	// Confirm that discovered files belong to the configured root.
	for _, book := range books {
		expected := filepath.Join(
			root,
			filepath.FromSlash(book.RelativePath),
		)

		if !pathContains(root, book.Path) ||
			filepath.Clean(book.Path) != filepath.Clean(expected) {
			return result, fmt.Errorf(
				"discovered file outside library root",
			)
		}
	}

	syncStart := time.Now()

	result.SyncResult, err = SyncLibraryByID(
		db, libraryID, books,
	)

	result.SyncMS = time.Since(syncStart).Milliseconds()
	result.DurationMS = time.Since(start).Milliseconds()

	if err != nil {
		return result, fmt.Errorf(
			"library synchronization: %w", err,
		)
	}

	return result, nil
}
