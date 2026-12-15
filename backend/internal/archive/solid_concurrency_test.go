package archive

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestSolidRARConcurrency(t *testing.T) {
	first, err := acquireSolidRAR()
	if err != nil {
		t.Fatal(err)
	}
	defer first()

	second, err := acquireSolidRAR()
	if err != nil {
		t.Fatal(err)
	}
	defer second()

	if _, err := acquireSolidRAR(); !errors.Is(err, ErrSolidRARBusy) {
		t.Fatal("Third operation was not rejected")
	}

	stream := &solidRARStream{
		ReadCloser: io.NopCloser(strings.NewReader("page")),
		release:    first,
	}

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}

	third, err := acquireSolidRAR()
	if err != nil {
		t.Fatal("Released slot unavailable:", err)
	}
	defer third()

	if _, err := acquireSolidRAR(); !errors.Is(err, ErrSolidRARBusy) {
		t.Fatal("Repeated close released extra slots")
	}

	t.Log("Two-operation concurrency limit verified.")
	t.Log("Stream closure releases processing slots.")
	t.Log("Repeated closure is safe.")
}

func TestSolidRARCloseFailure(t *testing.T) {
	release, err := acquireSolidRAR()
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	stream := &solidRARStream{
		ReadCloser: failingSolidCloser{},
		release:    release,
	}

	if err := stream.Close(); err == nil {
		t.Fatal("Expected close failure")
	}

	if len(solidRARSlots) != 0 {
		t.Fatal("Processing slot leaked after close failure")
	}

	t.Log("Close failure does not leak processing slots.")
}

type failingSolidCloser struct{}

func (failingSolidCloser) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (failingSolidCloser) Close() error {
	return errors.New("synthetic close failure")
}
