package archive

import (
	"context"
	"fmt"
)

// VerifyOpenedPageOrder compares physical ZIP entry order
// against the reader's sorted page index without reopening
// the underlying archive.
func VerifyOpenedPageOrder(
	ctx context.Context,
	book Book,
) (PageOrderEvidence, error) {
	if err := ctx.Err(); err != nil {
		return PageOrderEvidence{}, err
	}

	original := book

	if secured, ok := book.(*securedArchive); ok {
		book = secured.Book
	}

	cbz, ok := book.(*CBZ)
	if !ok {
		return PageOrderEvidence{},
			fmt.Errorf("unsupported opened archive format")
	}

	names := make([]string, 0, cbz.PageCount())

	for _, entry := range cbz.reader.File {
		if err := ctx.Err(); err != nil {
			return PageOrderEvidence{}, err
		}

		if entry.FileInfo().IsDir() ||
			!eligibleOrderImage(entry.Name, "cbz") {
			continue
		}

		if len(names) >= MaxArchivePages {
			return PageOrderEvidence{}, ErrArchivePageLimit
		}

		names = append(names, entry.Name)
	}

	return comparePageOrder(ctx, names, original)
}
