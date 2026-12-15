package securefs

import (
	"io/fs"
	"os"
	"path/filepath"
)

type VerifiedArchiveFilesystem struct {
	root     *SecureArchiveRoot
	filename string
	expected os.FileInfo
}

func NewVerifiedArchiveFilesystem(
	root *SecureArchiveRoot,
	filename string,
	expected os.FileInfo,
) (*VerifiedArchiveFilesystem, error) {
	if root == nil ||
		expected == nil ||
		!expected.Mode().IsRegular() ||
		!filepath.IsAbs(filename) {
		return nil, ErrUnsafeArchivePath
	}

	return &VerifiedArchiveFilesystem{
		root:     root,
		filename: filepath.Clean(filename),
		expected: expected,
	}, nil
}

func (f *VerifiedArchiveFilesystem) Open(
	name string,
) (fs.File, error) {
	if filepath.Clean(name) != f.filename {
		return nil, &fs.PathError{
			Op:   "open",
			Path: name,
			Err:  fs.ErrNotExist,
		}
	}

	return f.root.OpenVerified(
		f.filename,
		f.expected.Size(),
		f.expected.ModTime().UnixNano(),
		f.expected,
	)
}

var _ fs.FS = (*VerifiedArchiveFilesystem)(nil)
