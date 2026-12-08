// Package librarysecurity validates authorized library directories.
package librarysecurity

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CanonicalDirectory resolves an absolute directory path,
// including symbolic links, and verifies its existence.
func CanonicalDirectory(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("directory is required")
	}

	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("absolute directory path required")
	}

	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("directory unavailable")
	}

	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("invalid directory")
	}

	return filepath.Clean(resolved), nil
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
