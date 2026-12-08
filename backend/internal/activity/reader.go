// Package activity coordinates interactive reading with
// resource-intensive background operations.
package activity

import (
	"sync"
	"time"
)

// ReaderCooldown reserves resources briefly after the last
// interactive reader request has completed.
const ReaderCooldown = 750 * time.Millisecond

// ReaderTracker tracks concurrent interactive reader requests
// and recent reading activity.
type ReaderTracker struct {
	mu       sync.Mutex
	active   int
	lastRead time.Time
}

// Reader is the shared process-wide interactive activity tracker.
var Reader ReaderTracker

// Begin records an interactive reader request and returns
// an idempotent function that marks the request as finished.
func (t *ReaderTracker) Begin() func() {
	t.mu.Lock()
	t.active++
	t.mu.Unlock()

	var once sync.Once

	return func() {
		once.Do(func() {
			t.mu.Lock()
			defer t.mu.Unlock()

			t.active--
			t.lastRead = time.Now()
		})
	}
}

// Busy reports whether interactive reading is active or
// the reader cooldown period has not yet elapsed.
func (t *ReaderTracker) Busy() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.active > 0 ||
		time.Since(t.lastRead) < ReaderCooldown
}

// Active returns the current number of interactive requests.
func (t *ReaderTracker) Active() int {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.active
}
