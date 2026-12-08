package archive

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

type Book interface {
	PageCount() int
	PageName(index int) (string, error)
	OpenPage(index int) (io.ReadCloser, error)
	Close() error
}

func DetectFormat(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var header [8]byte

	n, err := io.ReadFull(file, header[:])
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return "", err
	}

	data := header[:n]

	switch {
	case bytes.HasPrefix(data, []byte{0x50, 0x4b, 0x03, 0x04}),
		bytes.HasPrefix(data, []byte{0x50, 0x4b, 0x05, 0x06}),
		bytes.HasPrefix(data, []byte{0x50, 0x4b, 0x07, 0x08}):
		return "cbz", nil

	case bytes.HasPrefix(data, []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00}),
		bytes.HasPrefix(data, []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x01, 0x00}):
		return "cbr", nil

	default:
		return "", fmt.Errorf("unrecognized archive signature")
	}
}

func Open(filename string) (Book, error) {
	format, err := DetectFormat(filename)
	if err != nil {
		return nil, err
	}

	switch format {
	case "cbz":
		return OpenCBZ(filename)
	case "cbr":
		return OpenCBR(filename)
	default:
		return nil, fmt.Errorf("unsupported archive format")
	}
}

func IsSupported(format string) bool {
	switch strings.ToLower(format) {
	case "cbz", "cbr":
		return true
	default:
		return false
	}
}

var _ Book = (*CBZ)(nil)
var _ Book = (*CBR)(nil)
