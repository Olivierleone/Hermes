package archive

import (
	"fmt"
	"io"
	"path"
	"sort"
	"strings"

	"github.com/nwaples/rardecode/v2"
)

type CBR struct {
	filename string
	pages    []*rardecode.File
	solid    bool
}

func OpenCBR(filename string) (*CBR, error) {
	files, err := rardecode.List(filename)
	if err != nil {
		return nil, err
	}

	book := &CBR{
		filename: filename,
	}

	for _, file := range files {
		if file.IsDir {
			continue
		}

		if file.Solid {
			book.solid = true
		}

		name := strings.ReplaceAll(file.Name, "\\", "/")
		base := path.Base(name)

		if strings.HasPrefix(base, ".") ||
			strings.Contains(name, "__MACOSX/") {
			continue
		}

		switch strings.ToLower(path.Ext(name)) {
		case ".jpg", ".jpeg", ".png", ".webp",
			".gif", ".avif", ".bmp":

			book.pages = append(book.pages, file)
		}
	}

	sort.SliceStable(book.pages, func(i, j int) bool {
		return naturalLess(
			book.pages[i].Name,
			book.pages[j].Name,
		)
	})

	if len(book.pages) == 0 {
		return nil, fmt.Errorf("no images found in CBR archive")
	}

	return book, nil
}

func (c *CBR) PageCount() int {
	return len(c.pages)
}

func (c *CBR) IsSolid() bool {
	return c.solid
}

func (c *CBR) PageName(index int) (string, error) {
	if index < 0 || index >= len(c.pages) {
		return "", fmt.Errorf("page index out of range")
	}

	return c.pages[index].Name, nil
}

func (c *CBR) OpenPage(index int) (io.ReadCloser, error) {
	if index < 0 || index >= len(c.pages) {
		return nil, fmt.Errorf("page index out of range")
	}

	file := c.pages[index]

	if !file.Solid {
		return file.Open()
	}

	reader, err := rardecode.OpenReader(c.filename)
	if err != nil {
		return nil, err
	}

	for {
		header, err := reader.Next()
		if err != nil {
			reader.Close()

			if err == io.EOF {
				return nil, fmt.Errorf("page not found")
			}

			return nil, err
		}

		if !header.IsDir && header.Name == file.Name {
			return reader, nil
		}
	}
}

func (c *CBR) Close() error {
	return nil
}
