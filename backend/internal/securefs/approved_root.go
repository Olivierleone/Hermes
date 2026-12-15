package securefs

import (
	"os"
	"path/filepath"
	"strings"
)

// OpenApprovedArchiveRoot anchors access to an explicitly
// configured administrator-approved directory.
func OpenApprovedArchiveRoot(
	directory string,
) (*SecureArchiveRoot, error) {
	if !filepath.IsAbs(directory) {
		return nil, ErrUnsafeArchivePath
	}

	directory = filepath.Clean(directory)

	for _, configured := range filepath.SplitList(
		os.Getenv("HERMES_ALLOWED_ROOTS"),
	) {
		if strings.TrimSpace(configured) == "" {
			continue
		}

		approved, err := CanonicalDirectory(configured)
		if err != nil {
			continue
		}

		relative, err := filepath.Rel(approved, directory)

		if err != nil || !filepath.IsLocal(relative) {
			continue
		}

		root, err := os.OpenRoot(approved)
		if err != nil {
			continue
		}

		if relative == "." {
			return &SecureArchiveRoot{
				root: root,
				path: directory,
			}, nil
		}

		child, err := root.OpenRoot(relative)
		root.Close()

		if err != nil {
			continue
		}

		return &SecureArchiveRoot{
			root: child,
			path: directory,
		}, nil
	}

	return nil, ErrUnsafeArchivePath
}
