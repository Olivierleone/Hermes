package archive

import (
	"archive/zip"
	"context"
	"fmt"
	"path"
	"strings"
)

// PageOrderEvidence describes whether physical archive
// image order agrees with the reader's sorted page index.
//
// Agreement does not prove which ordering convention
// was used by the ComicInfo author.
type PageOrderEvidence struct {
	Matches   bool
	PageCount int
	Reason    string
}

// comparePageOrder rejects duplicate image names and
// differences between physical and reader image order.
func comparePageOrder(
	ctx context.Context,
	names []string,
	book Book,
) (PageOrderEvidence, error) {
	result := PageOrderEvidence{
		PageCount: book.PageCount(),
	}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	if result.PageCount < 1 ||
		result.PageCount > MaxArchivePages ||
		len(names) != result.PageCount {
		result.Reason = "page_count_mismatch"
		return result, nil
	}

	seen := make(map[string]bool, len(names))

	for index, name := range names {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		key := strings.ToLower(
			strings.ReplaceAll(name, "\\", "/"),
		)

		if seen[key] {
			result.Reason = "duplicate_image_name"
			return result, nil
		}

		seen[key] = true

		readerName, err := book.PageName(index)

		if err != nil {
			return result, err
		}

		if name != readerName {
			result.Reason = "different_page_order"
			return result, nil
		}
	}

	result.Matches = true
	result.Reason = "archive_and_reader_order_agree"

	return result, nil
}

// eligibleOrderImage applies the corresponding reader's
// image filtering rules without opening image streams.
func eligibleOrderImage(
	name, format string,
) bool {
	switch format {
	case "cbz":
		base := path.Base(name)

		if strings.HasPrefix(base, ".") ||
			strings.HasPrefix(name, "__MACOSX/") {
			return false
		}

	case "cbr":
		name = strings.ReplaceAll(name, "\\", "/")

		if strings.HasPrefix(path.Base(name), ".") ||
			strings.Contains(name, "__MACOSX/") {
			return false
		}

	default:
		return false
	}

	switch strings.ToLower(path.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp",
		".gif", ".avif", ".bmp":
		return true

	default:
		return false
	}
}

// VerifyArchivePageOrder checks archive entry ordering
// without decompressing individual comic pages.
//
// Callers must authorize the archive and validate its
// source fingerprint before and after inspection.
func VerifyArchivePageOrder(
	ctx context.Context,
	filename string,
	book Book,
) (PageOrderEvidence, error) {
	if err := ctx.Err(); err != nil {
		return PageOrderEvidence{}, err
	}

	format, err := DetectFormat(filename)

	if err != nil {
		return PageOrderEvidence{}, err
	}

	names := make([]string, 0)

	appendName := func(name string) error {
		if err := ctx.Err(); err != nil {
			return err
		}

		if !eligibleOrderImage(name, format) {
			return nil
		}

		if len(names) >= MaxArchivePages {
			return ErrArchivePageLimit
		}

		names = append(names, name)
		return nil
	}

	switch format {
	case "cbz":
		reader, err := zip.OpenReader(filename)

		if err != nil {
			return PageOrderEvidence{}, err
		}

		defer reader.Close()

		for _, entry := range reader.File {
			if entry.FileInfo().IsDir() {
				continue
			}

			if err := appendName(entry.Name); err != nil {
				return PageOrderEvidence{}, err
			}
		}

	case "cbr":
		entries, err := listCBRFiles(filename)

		if err != nil {
			return PageOrderEvidence{}, err
		}

		for _, entry := range entries {
			if entry.IsDir {
				continue
			}

			if err := appendName(entry.Name); err != nil {
				return PageOrderEvidence{}, err
			}
		}

	default:
		return PageOrderEvidence{},
			fmt.Errorf("unsupported archive format")
	}

	return comparePageOrder(ctx, names, book)
}
