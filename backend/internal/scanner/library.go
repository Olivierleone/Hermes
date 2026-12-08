package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
)

// LegacyLibraryID identifies the original library whose book IDs
// must remain compatible with pre-v0.4.0 databases.
const LegacyLibraryID = "default"

// BookID generates a deterministic identity for a library entry.
//
// The default library retains the original relative-path hash.
// Additional libraries include their ID in the hash input to
// prevent identical relative paths from sharing book identities.
//
// Native path separators are normalized without changing literal
// backslashes in filenames on Unix systems.
//
// Renaming a file changes its identity. Moving an entire library
// without changing relative paths or its library ID preserves it.
func BookID(libraryID, relativePath string) string {
	relativePath = filepath.ToSlash(relativePath)

	input := relativePath

	if libraryID != LegacyLibraryID {
		input = libraryID + "\x00" + relativePath
	}

	hash := sha256.Sum256([]byte(input))

	return hex.EncodeToString(hash[:])
}

// ScanLibrary discovers books belonging to one library and assigns
// library-aware identities without opening archive contents.
//
// Returns an error if the library ID or root is invalid,
// or if filesystem scanning fails.
func ScanLibrary(libraryID, root string) ([]Book, error) {
	if strings.TrimSpace(libraryID) == "" {
		return nil, fmt.Errorf("library ID is required")
	}

	if strings.ContainsRune(libraryID, '\x00') {
		return nil, fmt.Errorf("library ID contains an invalid character")
	}

	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("library root is required")
	}

	books, err := Scan(root)
	if err != nil {
		return nil, err
	}

	for i := range books {
		books[i].ID = BookID(
			libraryID,
			books[i].RelativePath,
		)
	}

	return books, nil
}
