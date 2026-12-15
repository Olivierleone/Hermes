package rardecode

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestHermesSolidDecompressionBudget(t *testing.T) {
	deadline := time.Now().Add(time.Minute)
	remaining := int64(1024)

	if err := discardHermesSolid(
		bytes.NewReader(make([]byte, 512)),
		&remaining,
		deadline,
	); err != nil {
		t.Fatal(err)
	}

	if remaining != 512 {
		t.Fatal("Incorrect remaining budget")
	}

	if err := discardHermesSolid(
		bytes.NewReader(make([]byte, 512)),
		&remaining,
		deadline,
	); err != nil {
		t.Fatal("Exact budget rejected:", err)
	}

	if remaining != 0 {
		t.Fatal("Budget accounting incorrect")
	}

	if err := discardHermesSolid(
		bytes.NewReader([]byte{1}),
		&remaining,
		deadline,
	); !errors.Is(err, ErrHermesSolidBudget) {
		t.Fatal("Excessive decompression accepted:", err)
	}

	t.Log("Cumulative decompression budget verified.")
}

func TestHermesSolidDecompressionDeadline(t *testing.T) {
	remaining := int64(1024)

	err := discardHermesSolid(
		bytes.NewReader(make([]byte, 128)),
		&remaining,
		time.Now().Add(-time.Second),
	)

	if !errors.Is(err, ErrHermesSolidTimeout) {
		t.Fatal("Expired deadline accepted:", err)
	}

	if remaining != 1024 {
		t.Fatal("Data processed after expired deadline")
	}

	t.Log("Expired decompression deadline rejected.")
}
