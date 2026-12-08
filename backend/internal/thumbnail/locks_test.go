package thumbnail

import (
	"testing"
	"time"
)

// TestKeyedLocksSameKey verifies that duplicate cover
// generation requests cannot hold the same lock concurrently.
func TestKeyedLocksSameKey(t *testing.T) {
	var locks KeyedLocks

	release := locks.Acquire("cover-a")
	defer release()

	acquired := make(chan struct{})

	go func() {
		unlock := locks.Acquire("cover-a")
		defer unlock()
		close(acquired)
	}()

	select {
	case <-acquired:
		t.Fatal("duplicate cover acquired before release")
	case <-time.After(50 * time.Millisecond):
	}

	release()

	select {
	case <-acquired:
	case <-time.After(time.Second):
		t.Fatal("waiting request did not acquire lock")
	}
}

// TestKeyedLocksDifferentKeys verifies that unrelated covers
// can be generated independently.
func TestKeyedLocksDifferentKeys(t *testing.T) {
	var locks KeyedLocks

	release := locks.Acquire("cover-a")
	defer release()

	acquired := make(chan struct{})

	go func() {
		unlock := locks.Acquire("cover-b")
		defer unlock()
		close(acquired)
	}()

	select {
	case <-acquired:
	case <-time.After(time.Second):
		t.Fatal("unrelated cover was blocked")
	}
}

// TestKeyedLocksCleanup verifies that idle entries are removed
// and releasing the same lock twice is safe.
func TestKeyedLocksCleanup(t *testing.T) {
	var locks KeyedLocks

	release := locks.Acquire("cover-a")

	release()
	release()

	locks.mutex.Lock()
	defer locks.mutex.Unlock()

	if len(locks.entries) != 0 {
		t.Fatal("idle cover lock was not removed")
	}
}
