//go:build linux || windows

package coverqueue

import (
	"path/filepath"
	"testing"
)

// TestExclusiveQueueOwnership verifies that two worker pools
// cannot simultaneously own the same database queue.
func TestExclusiveQueueOwnership(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hermes.db")

	release, err := AcquireOwnership(path)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	second, err := AcquireOwnership(path)

	if err == nil {
		second()
		t.Fatal("duplicate queue ownership was allowed")
	}

	release()

	third, err := AcquireOwnership(path)
	if err != nil {
		t.Fatal(err)
	}
	defer third()
}

// TestIndependentQueueOwnership verifies separate databases
// can operate their background queues independently.
func TestIndependentQueueOwnership(t *testing.T) {
	root := t.TempDir()

	first, err := AcquireOwnership(
		filepath.Join(root, "first.db"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer first()

	second, err := AcquireOwnership(
		filepath.Join(root, "second.db"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer second()
}
