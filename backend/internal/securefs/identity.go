package securefs

import (
	"os"
	"path/filepath"
)

// ValidateIdentity checks archive identity without opening
// a separate archive data handle.
func (s *SecureArchiveRoot) ValidateIdentity(
	filename string,
	expected os.FileInfo,
) error {
	if expected == nil ||
		!expected.Mode().IsRegular() ||
		!filepath.IsAbs(filename) {
		return ErrUnsafeArchivePath
	}

	relative, err := filepath.Rel(s.path, filename)

	if err != nil ||
		relative == "." ||
		!filepath.IsLocal(relative) {
		return ErrUnsafeArchivePath
	}

	current, err := s.root.Stat(relative)
	if err != nil {
		return err
	}

	if !current.Mode().IsRegular() ||
		current.Size() != expected.Size() ||
		!current.ModTime().Equal(expected.ModTime()) ||
		!os.SameFile(expected, current) {
		return ErrArchiveIdentityChanged
	}

	return nil
}
