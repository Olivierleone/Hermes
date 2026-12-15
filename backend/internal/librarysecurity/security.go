// Package librarysecurity validates authorized library directories.
package librarysecurity

import (
	"fmt"
	"hermes/internal/securefs"
	"os"
	"path/filepath"
	"strings"
)

// CanonicalDirectory resolves an absolute directory path,
// including symbolic links, and verifies its existence.
func CanonicalDirectory(path string) (string, error) {
	return securefs.CanonicalDirectory(path)
}

// DirectoryContains reports whether a directory is equal to
// or contained within an approved directory.
func DirectoryContains(parent, candidate string) bool {
	relative, err := filepath.Rel(parent, candidate)

	if err != nil {
		return false
	}

	return relative == "." ||
		(relative != ".." &&
			!strings.HasPrefix(relative, ".."+string(filepath.Separator)) &&
			!filepath.IsAbs(relative))
}

// ValidateAllowedRoot restricts library management operations
// to directories explicitly approved by the server administrator.
//
// An empty allowlist denies access by default.
func ValidateAllowedRoot(path string) (string, error) {
	allowed := os.Getenv("HERMES_ALLOWED_ROOTS")

	if strings.TrimSpace(allowed) == "" {
		return "", fmt.Errorf(
			"permitted library directories are not configured",
		)
	}

	candidate, err := CanonicalDirectory(path)
	if err != nil {
		return "", err
	}

	for _, entry := range filepath.SplitList(allowed) {
		root, err := CanonicalDirectory(entry)
		if err != nil {
			continue
		}

		if DirectoryContains(root, candidate) {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("directory is outside permitted library roots")
}
