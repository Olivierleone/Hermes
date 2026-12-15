package rardecode

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const hermesIndexVersion = 1
const hermesMaxIndexBytes = 32 * 1024 * 1024
const hermesMaxEntries = 20000

var ErrHermesIndexUnsupported = errors.New(
	"rardecode: unsupported persistent index archive",
)

var ErrHermesIndexInvalid = errors.New(
	"rardecode: invalid persistent index",
)

type hermesIndexEntry struct {
	Header     FileHeader `json:"header"`
	DataOffset int64      `json:"offset"`
	WindowSize int64      `json:"window"`
	Decoder    int        `json:"decoder"`
	Checksum   []byte     `json:"checksum"`
}

type hermesIndex struct {
	Version  int                `json:"version"`
	Path     string             `json:"path"`
	Size     int64              `json:"size"`
	Modified int64              `json:"modified"`
	Entries  []hermesIndexEntry `json:"entries"`
}

// BuildHermesIndex creates a metadata-only index.
// It never writes to the original archive.
func BuildHermesIndex(filename string) ([]byte, error) {
	before, err := os.Stat(filename)
	if err != nil {
		return nil, err
	}

	files, err := List(filename)
	if err != nil {
		return nil, err
	}

	after, err := os.Stat(filename)
	if err != nil {
		return nil, err
	}

	if !os.SameFile(before, after) ||
		before.Size() != after.Size() ||
		!before.ModTime().Equal(after.ModTime()) {
		return nil, ErrHermesIndexInvalid
	}

	return EncodeHermesIndex(filename, files)
}

// EncodeHermesIndex serializes an existing archive listing.
// Callers must validate archive identity around the scan.
func EncodeHermesIndex(filename string, files []*File, opts ...Option) ([]byte, error) {
	filename, err := filepath.Abs(filename)
	if err != nil {
		return nil, err
	}

	before, err := hermesStatSource(filename, opts)
	if err != nil {
		return nil, err
	}

	if !before.Mode().IsRegular() {
		return nil, ErrHermesIndexUnsupported
	}

	if len(files) == 0 || len(files) > hermesMaxEntries {
		return nil, ErrHermesIndexUnsupported
	}

	index := hermesIndex{
		Version:  hermesIndexVersion,
		Path:     filename,
		Size:     before.Size(),
		Modified: before.ModTime().UnixNano(),
		Entries:  make([]hermesIndexEntry, 0, len(files)),
	}

	for _, file := range files {
		if len(file.vm.Files()) != 1 {
			return nil, fmt.Errorf("%w: multivolume", ErrHermesIndexUnsupported)
		}

		blocks := file.blocks

		blocks.mu.RLock()

		if len(blocks.blocks) != 1 {
			blocks.mu.RUnlock()
			return nil, ErrHermesIndexUnsupported
		}

		h := *blocks.blocks[0]

		blocks.mu.RUnlock()

		if !h.first || !h.last ||
			h.volnum != 0 ||
			h.blocknum != 0 ||
			h.packedOff != 0 {
			return nil, fmt.Errorf("%w: split-block", ErrHermesIndexUnsupported)
		}

		if h.arcSolid || h.Solid {
			return nil, fmt.Errorf("%w: solid", ErrHermesIndexUnsupported)
		}

		if h.Encrypted || h.HeaderEncrypted ||
			len(h.key) != 0 ||
			len(h.iv) != 0 ||
			len(h.hashKey) != 0 {
			return nil, fmt.Errorf("%w: encryption", ErrHermesIndexUnsupported)
		}

		if h.UnKnownSize {
			return nil, fmt.Errorf("%w: unknown-size", ErrHermesIndexUnsupported)
		}

		if h.LinkType != 0 {
			return nil, fmt.Errorf("%w: redirected-entry", ErrHermesIndexUnsupported)
		}

		if len(h.errs) != 0 {
			return nil, fmt.Errorf("%w: decoder-entry-error", ErrHermesIndexUnsupported)
		}

		if h.IsDir {
			if h.PackedSize != 0 ||
				h.UnPackedSize != 0 ||
				h.decVer != decodeNone {
				return nil, fmt.Errorf(
					"%w: unsupported-directory-data",
					ErrHermesIndexUnsupported,
				)
			}
		}

		if h.IsDir && h.hash == nil && len(h.sum) == 0 {
			// Empty directories may legitimately have no checksum.
		} else {
			if h.hash == nil || len(h.sum) != 4 {
				return nil, fmt.Errorf(
					"%w: missing-or-unsupported-checksum",
					ErrHermesIndexUnsupported,
				)
			}

			probe := []byte("hermes-index-crc32")

			actual := h.hash()
			_, _ = actual.Write(probe)

			expected := newLittleEndianCRC32()
			_, _ = expected.Write(probe)

			if !bytes.Equal(
				actual.Sum(nil), expected.Sum(nil),
			) {
				return nil, fmt.Errorf(
					"%w: checksum-algorithm",
					ErrHermesIndexUnsupported,
				)
			}
		}

		entry := hermesIndexEntry{
			Header:     h.FileHeader,
			DataOffset: h.dataOff,
			WindowSize: h.winSize,
			Decoder:    h.decVer,
			Checksum:   append([]byte(nil), h.sum...),
		}

		if !validHermesEntry(entry, index.Size) {
			return nil, fmt.Errorf("%w: invalid-entry-decoder-%d", ErrHermesIndexUnsupported, entry.Decoder)
		}

		index.Entries = append(index.Entries, entry)
	}

	after, err := hermesStatSource(filename, opts)
	if err != nil {
		return nil, err
	}

	if !os.SameFile(before, after) ||
		before.Size() != after.Size() ||
		!before.ModTime().Equal(after.ModTime()) {
		return nil, ErrHermesIndexInvalid
	}

	payload, err := json.Marshal(index)
	if err != nil {
		return nil, err
	}

	if len(payload)+sha256.Size > hermesMaxIndexBytes {
		return nil, ErrHermesIndexUnsupported
	}

	digest := sha256.Sum256(payload)

	result := make([]byte, 0, len(payload)+sha256.Size)
	result = append(result, digest[:]...)
	result = append(result, payload...)

	return result, nil
}

func validHermesEntry(e hermesIndexEntry, size int64) bool {
	h := e.Header

	if h.Name == "" ||

		h.Solid ||
		h.Encrypted ||
		h.HeaderEncrypted ||
		h.UnKnownSize ||
		h.LinkType != 0 ||
		h.PackedSize < 0 ||
		h.UnPackedSize < 0 ||
		e.DataOffset <= 0 ||
		e.DataOffset > size ||
		h.PackedSize > size-e.DataOffset ||
		e.WindowSize < 0 ||
		e.WindowSize > DefaultMaxDictionarySize {
		return false
	}

	if h.IsDir {
		return h.PackedSize == 0 &&
			h.UnPackedSize == 0 &&
			e.Decoder == decodeNone &&
			(len(e.Checksum) == 0 ||
				len(e.Checksum) == 4)
	}

	if len(e.Checksum) != 4 {
		return false
	}

	switch e.Decoder {
	case decodeNone:
		return h.PackedSize == h.UnPackedSize

	case decode29Ver, decode50Ver, decode70Ver:
		return e.WindowSize > 0

	default:
		return false
	}
}

// RestoreHermesIndex reconstructs entries without
// traversing all archive headers again.
//
// Experimental: only use trusted local index files.
func RestoreHermesIndex(
	filename string,
	data []byte,
	opts ...Option,
) ([]*File, error) {
	if len(data) <= sha256.Size ||
		len(data) > hermesMaxIndexBytes {
		return nil, ErrHermesIndexInvalid
	}

	payload := data[sha256.Size:]
	digest := sha256.Sum256(payload)

	if !bytes.Equal(data[:sha256.Size], digest[:]) {
		return nil, ErrHermesIndexInvalid
	}

	var index hermesIndex

	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&index); err != nil {
		return nil, ErrHermesIndexInvalid
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, ErrHermesIndexInvalid
	}

	filename, err := filepath.Abs(filename)
	if err != nil {
		return nil, err
	}

	stat, err := hermesStatSource(filename, opts)
	if err != nil {
		return nil, err
	}

	if !stat.Mode().IsRegular() ||
		index.Version != hermesIndexVersion ||
		index.Path != filename ||
		index.Size != stat.Size() ||
		index.Modified != stat.ModTime().UnixNano() ||
		len(index.Entries) == 0 ||
		len(index.Entries) > hermesMaxEntries {
		return nil, ErrHermesIndexInvalid
	}

	dir, name := filepath.Split(filename)

	vm := &volumeManager{
		dir:   dir,
		files: []string{name},
		opt:   getOptions(opts),
	}

	files := make([]*File, 0, len(index.Entries))

	var previousEnd int64

	for _, entry := range index.Entries {
		if !validHermesEntry(entry, stat.Size()) ||
			entry.DataOffset < previousEnd {
			return nil, ErrHermesIndexInvalid
		}

		previousEnd = entry.DataOffset +
			entry.Header.PackedSize

		h := &fileBlockHeader{
			first:     true,
			last:      true,
			arcSolid:  false,
			dataOff:   entry.DataOffset,
			packedOff: 0,
			blocknum:  0,
			volnum:    0,
			winSize:   entry.WindowSize,
			decVer:    entry.Decoder,

			sum:        append([]byte(nil), entry.Checksum...),
			FileHeader: entry.Header,
		}

		if len(entry.Checksum) == 4 {
			h.hash = newLittleEndianCRC32
		}

		files = append(files, &File{
			FileHeader: entry.Header,
			blocks:     newFileBlockList(h),
			vm:         vm,
		})
	}

	if len(files) != len(index.Entries) {
		return nil, fmt.Errorf(
			"%w: entry count mismatch",
			ErrHermesIndexInvalid,
		)
	}

	return files, nil
}

// hermesStatSource validates the actual source through the
// same filesystem used by the archive decoder.
func hermesStatSource(
	filename string,
	opts []Option,
) (fs.FileInfo, error) {
	options := getOptions(opts)

	file, err := options.fs.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return file.Stat()
}
