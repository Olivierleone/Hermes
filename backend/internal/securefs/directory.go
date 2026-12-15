package securefs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
