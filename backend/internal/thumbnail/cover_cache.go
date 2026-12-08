package thumbnail

import (
	"fmt"
	"os"
	"path/filepath"
)

// CoverLocks coordinates cover generation across HTTP handlers
// and background workers within the same Hermes process.
var CoverLocks KeyedLocks

// CacheDirectory returns the configured Hermes cache directory.
// Preserves the original default location for compatibility.
func CacheDirectory() string {
	directory := os.Getenv("HERMES_CACHE_DIR")

	if directory == "" {
		directory = filepath.Join(
			os.TempDir(), "hermes-data", "cache",
		)
	}

	return directory
}

// CoverFilename returns the existing versioned cover cache key.
// Preserves compatibility with previously generated covers.
func CoverFilename(
	id string,
	modified int64,
	size int64,
) string {
	return fmt.Sprintf(
		"%s-%d-%d-v1-600.jpg",
		id,
		modified,
		size,
	)
}

// CoverPath returns the cached cover destination for a
// specific source archive identity.
func CoverPath(
	id string,
	modified int64,
	size int64,
) string {
	return filepath.Join(
		CacheDirectory(),
		"covers",
		CoverFilename(id, modified, size),
	)
}

// CoverExists reports whether a nonempty regular cached
// cover file exists at the supplied destination.
func CoverExists(destination string) bool {
	info, err := os.Stat(destination)

	return err == nil &&
		info.Mode().IsRegular() &&
		info.Size() > 0
}
