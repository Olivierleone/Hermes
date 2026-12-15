package securefs

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrUnsafeArchivePath = errors.New(
	"unsafe archive path",
)

var ErrArchiveIdentityChanged = errors.New(
	"archive source identity changed",
)

type SecureArchiveRoot struct {
	root *os.Root
	path string
}

func OpenSecureArchiveRoot(
	directory string,
) (*SecureArchiveRoot, error) {
	canonical, err := CanonicalDirectory(directory)
	if err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, err
	}

	return &SecureArchiveRoot{
		root: root,
		path: canonical,
	}, nil
}

func (s *SecureArchiveRoot) Close() error {
	return s.root.Close()
}

func (s *SecureArchiveRoot) OpenVerified(
	filename string,
	size int64,
	modified int64,
	expected os.FileInfo,
) (*os.File, error) {
	if !filepath.IsAbs(filename) {
		return nil, ErrUnsafeArchivePath
	}

	relative, err := filepath.Rel(s.path, filename)

	if err != nil ||
		relative == "." ||
		!filepath.IsLocal(relative) {
		return nil, ErrUnsafeArchivePath
	}

	file, err := s.root.Open(relative)
	if err != nil {
		return nil, err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() != size ||
		info.ModTime().UnixNano() != modified {
		file.Close()
		return nil, ErrArchiveIdentityChanged
	}

	if expected != nil &&
		!os.SameFile(expected, info) {
		file.Close()
		return nil, ErrArchiveIdentityChanged
	}

	return file, nil
}
