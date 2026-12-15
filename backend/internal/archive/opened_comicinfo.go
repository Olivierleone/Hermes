package archive

import "fmt"

// ReadOpenedComicInfo reads embedded XML from an existing
// CBZ reader without reopening or reindexing the archive.
//
// The caller retains ownership of the archive.
func ReadOpenedComicInfo(book Book) ([]byte, error) {
	if secured, ok := book.(*securedArchive); ok {
		book = secured.Book
	}

	cbz, ok := book.(*CBZ)
	if !ok {
		return nil, fmt.Errorf(
			"unsupported opened metadata archive format",
		)
	}

	return readCBZComicInfoReader(cbz.reader)
}
