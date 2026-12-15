package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strings"
)

// CBZ represents a ZIP-based comic archive with an open ZIP reader
// and a naturally sorted index of supported image entries.
// Image contents are decompressed on demand rather than preloaded.
type CBZ struct {
	reader *boundedZIPReader
	pages  []*zip.File
}

// OpenCBZ opens a ZIP-based comic archive and builds its page index.
//
// Directory entries, hidden files, macOS metadata entries and
// unsupported file extensions are excluded. Pages are naturally
// sorted to preserve their intended reading order.
//
// Returns an error if the archive cannot be opened or contains
// no supported images. The caller must close the returned book.
func OpenCBZ(filename string) (*CBZ, error) {
	reader, err := openBoundedZIP(filename)
	if err != nil {
		return nil, err
	}

	return indexCBZReader(reader)
}

// OpenCBZFile opens an already verified archive handle.
// Ownership transfers to this function, including on error.
func OpenCBZFile(file *os.File) (*CBZ, error) {
	reader, err := openBoundedZIPFile(file)
	if err != nil {
		return nil, err
	}

	return indexCBZReader(reader)
}

func indexCBZReader(reader *boundedZIPReader) (*CBZ, error) {

	pages := make([]*zip.File, 0, len(reader.File))

	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		name := path.Base(file.Name)

		if strings.HasPrefix(name, ".") ||
			strings.HasPrefix(file.Name, "__MACOSX/") {
			continue
		}

		ext := strings.ToLower(path.Ext(name))

		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp",
			".gif", ".avif", ".bmp":
			if len(pages) >= MaxArchivePages {
				reader.Close()
				return nil, ErrArchivePageLimit
			}

			pages = append(pages, file)
		}
	}

	if len(pages) == 0 {
		reader.Close()
		return nil, fmt.Errorf("no supported images found")
	}

	sort.SliceStable(pages, func(i, j int) bool {
		return naturalLess(pages[i].Name, pages[j].Name)
	})

	return &CBZ{
		reader: reader,
		pages:  pages,
	}, nil
}

// PageCount returns the number of supported images in the archive.
func (c *CBZ) PageCount() int {
	return len(c.pages)
}

// OpenPage opens a decompression stream for the requested page.
//
// Index is zero-based. Returns an error for an invalid index
// or an unreadable ZIP entry. The caller must close the stream.
func (c *CBZ) OpenPage(index int) (io.ReadCloser, error) {
	if index < 0 || index >= len(c.pages) {
		return nil, fmt.Errorf("page out of range: %d", index)
	}

	if c.pages[index].UncompressedSize64 > uint64(MaxPageBytes) {
		return nil, ErrPageSizeLimit
	}

	stream, err := c.pages[index].Open()

	if err != nil {
		return nil, err
	}

	return limitPageStream(stream), nil
}

// PageName returns the original archive entry name for a page.
// Index is zero-based. Returns an error if the index is invalid.
func (c *CBZ) PageName(index int) (string, error) {
	if index < 0 || index >= len(c.pages) {
		return "", fmt.Errorf("page out of range: %d", index)
	}

	return c.pages[index].Name, nil
}

// Close releases the underlying ZIP reader and its file handle.
// The book must not be used after it has been closed.
func (c *CBZ) Close() error {
	return c.reader.Close()
}
