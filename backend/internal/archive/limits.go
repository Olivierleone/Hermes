package archive

import (
	"errors"
	"io"
)

// MaxPageBytes bounds decompressed data returned by one
// comic page without limiting the complete archive size.
const MaxPageBytes int64 = 128 * 1024 * 1024

// MaxArchivePages bounds the supported image index.
const MaxArchivePages = 20000

// ErrPageSizeLimit indicates excessive decompressed data.
var ErrPageSizeLimit = errors.New("comic page size limit exceeded")

// ErrArchivePageLimit indicates excessive indexed pages.
var ErrArchivePageLimit = errors.New("archive page limit exceeded")

// boundedPageStream enforces an actual decompressed byte
// limit independently of archive-declared entry sizes.
type boundedPageStream struct {
	source    io.ReadCloser
	remaining int64
	exceeded  bool
}

// limitPageStream preserves streaming behavior while
// limiting the amount of decompressed data returned.
func limitPageStream(source io.ReadCloser) io.ReadCloser {
	return &boundedPageStream{
		source:    source,
		remaining: MaxPageBytes,
	}
}

// Read returns at most the configured page size.
// Exactly sized pages remain valid when followed by EOF.
func (s *boundedPageStream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	if s.exceeded {
		return 0, ErrPageSizeLimit
	}

	if s.remaining == 0 {
		var probe [1]byte

		n, err := s.source.Read(probe[:])

		if n > 0 {
			s.exceeded = true
			return 0, ErrPageSizeLimit
		}

		return 0, err
	}

	if int64(len(p)) > s.remaining {
		p = p[:int(s.remaining)]
	}

	n, err := s.source.Read(p)

	s.remaining -= int64(n)

	return n, err
}

// Close releases the underlying decompression stream.
func (s *boundedPageStream) Close() error {
	return s.source.Close()
}
