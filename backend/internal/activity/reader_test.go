package activity

import (
	"sync"
	"testing"
	"time"
)

// TestReaderInitiallyIdle verifies a new tracker does not
// block background generation.
func TestReaderInitiallyIdle(t *testing.T) {
	var tracker ReaderTracker

	if tracker.Busy() || tracker.Active() != 0 {
		t.Fatal("new reader tracker should be idle")
	}
}

// TestReaderActivity verifies active requests receive priority.
func TestReaderActivity(t *testing.T) {
	var tracker ReaderTracker

	finish := tracker.Begin()
	defer finish()

	if !tracker.Busy() || tracker.Active() != 1 {
		t.Fatal("active reader was not tracked")
	}
}

// TestConcurrentReaders verifies background generation remains
// deferred until all concurrent reader requests finish.
func TestConcurrentReaders(t *testing.T) {
	var tracker ReaderTracker

	first := tracker.Begin()
	second := tracker.Begin()

	if tracker.Active() != 2 {
		t.Fatal("expected two active readers")
	}

	first()

	if !tracker.Busy() || tracker.Active() != 1 {
		t.Fatal("remaining reader lost priority")
	}

	second()

	if tracker.Active() != 0 {
		t.Fatal("reader count did not return to zero")
	}
}

// TestReaderCooldown verifies background generation remains
// deferred briefly after interactive reading finishes.
func TestReaderCooldown(t *testing.T) {
	var tracker ReaderTracker

	finish := tracker.Begin()
	finish()

	if !tracker.Busy() {
		t.Fatal("reader cooldown was not applied")
	}

	// Simulate an elapsed cooldown without delaying the tests.
	tracker.mu.Lock()
	tracker.lastRead = time.Now().Add(-ReaderCooldown - time.Second)
	tracker.mu.Unlock()

	if tracker.Busy() {
		t.Fatal("reader cooldown did not expire")
	}
}

// TestReaderReleaseIdempotent verifies duplicate releases
// cannot corrupt the active request count.
func TestReaderReleaseIdempotent(t *testing.T) {
	var tracker ReaderTracker

	finish := tracker.Begin()

	finish()
	finish()
	finish()

	if tracker.Active() != 0 {
		t.Fatal("duplicate release corrupted reader count")
	}
}

// TestReaderConcurrentAccess verifies thread-safe tracking
// across simultaneous requests and background status checks.
func TestReaderConcurrentAccess(t *testing.T) {
	var tracker ReaderTracker
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			finish := tracker.Begin()
			defer finish()

			tracker.Busy()
			tracker.Active()
		}()
	}

	wg.Wait()

	if tracker.Active() != 0 {
		t.Fatal("concurrent reader requests leaked")
	}
}
