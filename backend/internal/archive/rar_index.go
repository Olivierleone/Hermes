package archive

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/nwaples/rardecode/v2"
)

const maxPersistentRARIndex = 32 * 1024 * 1024

var rarIndexWriteLocks [64]sync.Mutex

// Only index publication is serialized.
// Archive scanning and page extraction remain concurrent.
func rarIndexPublicationLock(filename string) *sync.Mutex {
	key := filepath.Clean(filename)

	if absolute, err := filepath.Abs(key); err == nil {
		key = absolute
	}

	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}

	digest := sha256.Sum256([]byte(key))

	return &rarIndexWriteLocks[int(digest[0])%len(rarIndexWriteLocks)]
}

// listCBRFiles preserves normal decoding when persistent
// indexing is disabled, unavailable or unsupported.
func listCBRFiles(filename string) ([]*rardecode.File, error) {
	return listCBRFilesWithOutcome(filename, nil)
}

// The optional outcome records cache-specific failures
// without interrupting ordinary archive reading.
func listCBRFilesWithOutcome(
	filename string,
	outcome *error,
) ([]*rardecode.File, error) {
	return listCBRFilesWithFilesystem(filename, outcome, nil)
}

func listCBRFilesWithFilesystem(
	filename string,
	outcome *error,
	filesystem fs.FS,
) ([]*rardecode.File, error) {
	var opts []rardecode.Option

	if filesystem != nil {
		opts = append(opts, rardecode.FileSystem(filesystem))
	}

	statSource := func(name string) (os.FileInfo, error) {
		if filesystem == nil {
			return os.Stat(name)
		}

		file, err := filesystem.Open(name)
		if err != nil {
			return nil, err
		}
		defer file.Close()

		return file.Stat()
	}

	directory := os.Getenv("HERMES_RAR_INDEX_DIR")

	if directory == "" {
		return rardecode.List(filename, opts...)
	}

	absolute, err := filepath.Abs(filename)
	if err != nil {
		return rardecode.List(filename, opts...)
	}

	before, err := statSource(absolute)
	if err != nil || !before.Mode().IsRegular() {
		return rardecode.List(filename, opts...)
	}

	if err := os.MkdirAll(directory, 0700); err != nil {
		return rardecode.List(filename, opts...)
	}

	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() ||
		info.Mode()&os.ModeSymlink != 0 ||
		!privateRARIndexDirectory(info) {
		return rardecode.List(filename, opts...)
	}

	indexPath := persistentRARIndexPath(directory, absolute, before)

	if data, err := readRARIndex(indexPath); err == nil {
		if files, err := rardecode.RestoreHermesIndex(
			absolute, data, opts...,
		); err == nil {
			after, statErr := statSource(absolute)

			if statErr == nil &&
				os.SameFile(before, after) &&
				before.Size() == after.Size() &&
				before.ModTime().Equal(after.ModTime()) &&
				persistentRARIdentity(before) == persistentRARIdentity(after) {
				return files, nil
			}
		}
	}

	// Scan exactly once on a cache miss.
	files, err := rardecode.List(absolute, opts...)
	if err != nil {
		return nil, err
	}

	after, err := statSource(absolute)
	if err != nil ||
		!os.SameFile(before, after) ||
		before.Size() != after.Size() ||
		!before.ModTime().Equal(after.ModTime()) ||
		persistentRARIdentity(before) != persistentRARIdentity(after) {
		return files, nil
	}

	data, err := rardecode.EncodeHermesIndex(
		absolute, files, opts...,
	)

	if err != nil {
		if outcome != nil {
			*outcome = err
		}
		return files, nil
	}

	final, err := statSource(absolute)
	if err != nil ||
		!os.SameFile(before, final) ||
		before.Size() != final.Size() ||
		!before.ModTime().Equal(final.ModTime()) ||
		persistentRARIdentity(before) != persistentRARIdentity(final) {
		return files, nil
	}

	// A cache write failure must not interrupt reading.
	writeErr := writeRARIndex(directory, indexPath, data)

	if outcome != nil {
		*outcome = writeErr
	}

	return files, nil
}

func readRARIndex(filename string) ([]byte, error) {
	info, err := os.Lstat(filename)
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() <= 0 ||
		info.Size() > maxPersistentRARIndex {
		return nil, fmt.Errorf("invalid RAR index file")
	}

	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if !opened.Mode().IsRegular() ||
		!os.SameFile(info, opened) {
		return nil, fmt.Errorf("RAR index changed")
	}

	data, err := io.ReadAll(
		io.LimitReader(file, maxPersistentRARIndex+1),
	)

	if err != nil {
		return nil, err
	}

	if len(data) > maxPersistentRARIndex {
		return nil, fmt.Errorf("RAR index exceeds limit")
	}

	return data, nil
}

func writeRARIndex(
	directory, filename string,
	data []byte,
) error {
	if len(data) == 0 ||
		len(data) > maxPersistentRARIndex {
		return fmt.Errorf("invalid RAR index size")
	}

	file, err := os.CreateTemp(directory, ".rar-index-*")
	if err != nil {
		return err
	}

	temporary := file.Name()

	defer os.Remove(temporary)
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}

	// Persistent RAR indexes and retry records are
	// regenerable cache data, not authoritative user data.
	// Avoid synchronous disk flushing on the reader path.
	// Atomic rename and validation protect ordinary reads;
	// interrupted writes after power loss are rebuilt.

	if err := file.Close(); err != nil {
		return err
	}

	lock := rarIndexPublicationLock(filename)

	lock.Lock()
	defer lock.Unlock()

	return os.Rename(temporary, filename)
}

// persistentRARIndexPath centralizes the cache fingerprint.
// Existing persistent indexes retain their original filenames.
func persistentRARIndexPath(
	directory, absolute string,
	info os.FileInfo,
) string {
	identity := fmt.Sprintf(
		"%s\x00%d\x00%d",
		absolute,
		info.Size(),
		info.ModTime().UnixNano(),
	)

	identity += "\x00" + persistentRARIdentity(info)

	key := sha256.Sum256([]byte(identity))

	return filepath.Join(
		directory,
		fmt.Sprintf("%x.ridx", key),
	)
}

// RARIndexPresent reports whether an index candidate exists
// for the current archive fingerprint.
//
// This deliberately avoids opening the original archive or
// parsing the saved index. Full index validation remains
// the responsibility of the normal archive reader.
func RARIndexPresent(filename string) bool {
	directory := os.Getenv("HERMES_RAR_INDEX_DIR")

	if directory == "" {
		return false
	}

	directoryInfo, err := os.Lstat(directory)

	if err != nil ||
		!directoryInfo.IsDir() ||
		directoryInfo.Mode()&os.ModeSymlink != 0 ||
		!privateRARIndexDirectory(directoryInfo) {
		return false
	}

	absolute, err := filepath.Abs(filename)
	if err != nil {
		return false
	}

	info, err := os.Stat(absolute)

	if err != nil || !info.Mode().IsRegular() {
		return false
	}

	filename = persistentRARIndexPath(
		directory, absolute, info,
	)

	cached, err := os.Lstat(filename)

	return err == nil &&
		cached.Mode().IsRegular() &&
		cached.Size() > 0 &&
		cached.Size() <= maxPersistentRARIndex
}
