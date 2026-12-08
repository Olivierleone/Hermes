package coverqueue

import (
	"fmt"
	"os"

	"hermes/internal/database"
)

// validateSource verifies that an archive remains a regular
// file and matches the source identity recorded by the scanner.
func validateSource(job database.CoverJob) error {
	info, err := os.Stat(job.Path)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("cover source is not a regular file")
	}

	if info.Size() != job.Size ||
		info.ModTime().UnixNano() != job.Modified {
		return fmt.Errorf("cover source identity changed")
	}

	return nil
}
