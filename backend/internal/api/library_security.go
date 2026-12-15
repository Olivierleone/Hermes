package api

import "hermes/internal/librarysecurity"

// validateAllowedRoot applies the shared server allowlist.
func validateAllowedRoot(path string) (string, error) {
	return librarysecurity.ValidateAllowedRoot(path)
}
