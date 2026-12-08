package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

type CBZ struct {
	reader *zip.ReadCloser
	pages  []*zip.File
}

func OpenCBZ(filename string) (*CBZ, error) {
	reader, err := zip.OpenReader(filename)
	if err != nil {
		return nil, err
	}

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

func (c *CBZ) PageCount() int {
	return len(c.pages)
}

func (c *CBZ) OpenPage(index int) (io.ReadCloser, error) {
	if index < 0 || index >= len(c.pages) {
		return nil, fmt.Errorf("page out of range: %d", index)
	}

	return c.pages[index].Open()
}

func (c *CBZ) PageName(index int) (string, error) {
	if index < 0 || index >= len(c.pages) {
		return "", fmt.Errorf("page out of range: %d", index)
	}

	return c.pages[index].Name, nil
}

func (c *CBZ) Close() error {
	return c.reader.Close()
}
