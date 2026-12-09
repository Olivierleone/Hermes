package archive

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// TestPageLimitNormal verifies ordinary page streams
// retain their original contents.
func TestPageLimitNormal(t *testing.T) {
	stream := limitPageStream(
		io.NopCloser(strings.NewReader("comic page")),
	)

	defer stream.Close()

	data, err := io.ReadAll(stream)

	if err != nil || string(data) != "comic page" {
		t.Fatalf("Page changed: %q, %v", data, err)
	}
}

// TestPageLimitExact verifies a stream exactly equal
// to the configured limit completes successfully.
func TestPageLimitExact(t *testing.T) {
	stream := &boundedPageStream{
		source:    io.NopCloser(strings.NewReader("12345")),
		remaining: 5,
	}

	defer stream.Close()

	data, err := io.ReadAll(stream)

	if err != nil || string(data) != "12345" {
		t.Fatalf("Exact boundary rejected: %q, %v", data, err)
	}
}

// TestPageLimitExceeded verifies oversized streams
// cannot return bytes beyond their configured limit.
func TestPageLimitExceeded(t *testing.T) {
	stream := &boundedPageStream{
		source:    io.NopCloser(strings.NewReader("123456")),
		remaining: 5,
	}

	defer stream.Close()

	data, err := io.ReadAll(stream)

	if !errors.Is(err, ErrPageSizeLimit) {
		t.Fatalf("Expected page size error, got %v", err)
	}

	if string(data) != "12345" {
		t.Fatalf("Unexpected returned bytes: %q", data)
	}
}

// TestPageLimitRepeatedRead verifies an exceeded stream
// cannot resume returning additional decompressed data.
func TestPageLimitRepeatedRead(t *testing.T) {
	stream := &boundedPageStream{
		source:    io.NopCloser(strings.NewReader("123456789")),
		remaining: 3,
	}

	defer stream.Close()

	_, err := io.ReadAll(stream)

	if !errors.Is(err, ErrPageSizeLimit) {
		t.Fatal("Expected page limit error")
	}

	buffer := make([]byte, 8)

	n, err := stream.Read(buffer)

	if n != 0 || !errors.Is(err, ErrPageSizeLimit) {
		t.Fatal("Exceeded stream resumed")
	}
}
