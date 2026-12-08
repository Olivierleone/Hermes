package api

import "hermes/internal/librarysecurity"

// canonicalDirectory delegates canonical path validation
// to the shared library security package.
func canonicalDirectory(path string) (string, error) {
	return librarysecurity.CanonicalDirectory(path)
}

// directoryContains delegates directory containment checks
// to the shared library security package.
func directoryContains(parent, candidate string) bool {
	return librarysecurity.DirectoryContains(parent, candidate)
}

// validateAllowedRoot applies the shared server allowlist.
func validateAllowedRoot(path string) (string, error) {
	return librarysecurity.ValidateAllowedRoot(path)
}
