// Package cache manages shared indexed archive lifetimes.
package cache

import (
	"fmt"
	"sync"
	"time"

	"hermes/internal/archive"
)

// entry stores an indexed archive, file identity,
// last-use timestamp and active borrower count.
type entry struct {
	book     archive.Book
	path     string
	size     int64
	modified int64
	lastUsed time.Time
	users    int
}

// pendingOpen represents one in-flight archive indexing
// operation shared by callers requesting the same identity.
//
// Waiters reserve their borrower references before the
// operation completes, preventing premature eviction.
type pendingOpen struct {
	path     string
	size     int64
	modified int64
	done     chan struct{}
	users    int
	item     *entry
	err      error
}

// ArchiveCache maintains a bounded cache of indexed archives.
//
// Slow archive opening runs outside the global mutex.
// Pending operations reserve capacity and identical requests
// share one indexing operation.
type ArchiveCache struct {
	mu      sync.Mutex
	entries map[string]*entry
	pending map[string]*pendingOpen
	maxOpen int
	open    func(string) (archive.Book, error)
}

// NewArchiveCache creates an empty cache with maxOpen
// capacity, defaulting to 16 for nonpositive values.
func NewArchiveCache(maxOpen int) *ArchiveCache {
	if maxOpen < 1 {
		maxOpen = 16
	}

	return &ArchiveCache{
		entries: make(map[string]*entry),
		pending: make(map[string]*pendingOpen),
		maxOpen: maxOpen,
		open:    archive.Open,
	}
}

// Acquire returns an indexed archive and an idempotent
// release callback for the supplied file identity.
//
// Identical concurrent requests share one opening operation.
// Unrelated archives can be acquired while indexing runs.
// Active and pending entries cannot be evicted.
//
// Call release after closing all associated page streams.
func (c *ArchiveCache) Acquire(
	id string,
	path string,
	size int64,
	modified int64,
) (archive.Book, func(), error) {
	c.mu.Lock()

	if existing, ok := c.entries[id]; ok {
		if existing.path == path &&
			existing.size == size &&
			existing.modified == modified {

			existing.users++
			existing.lastUsed = time.Now()

			c.mu.Unlock()

			return existing.book, c.releaseFunc(existing), nil
		}

		if existing.users > 0 {
			c.mu.Unlock()
			return nil, nil, fmt.Errorf("archive is currently in use")
		}

		existing.book.Close()
		delete(c.entries, id)
	}

	if operation, ok := c.pending[id]; ok {
		if operation.path != path ||
			operation.size != size ||
			operation.modified != modified {

			c.mu.Unlock()
			return nil, nil, fmt.Errorf("archive is currently opening")
		}

		// Reserve the reference before releasing the mutex.
		operation.users++
		c.mu.Unlock()

		<-operation.done

		if operation.err != nil {
			return nil, nil, operation.err
		}

		return operation.item.book,
			c.releaseFunc(operation.item), nil
	}

	// Pending opens consume cache capacity.
	if len(c.entries)+len(c.pending) >= c.maxOpen {
		if !c.evict() {
			c.mu.Unlock()
			return nil, nil, fmt.Errorf("archive cache is busy")
		}
	}

	operation := &pendingOpen{
		path:     path,
		size:     size,
		modified: modified,
		done:     make(chan struct{}),
		users:    1,
	}

	c.pending[id] = operation

	// Archive indexing must never hold the global mutex.
	c.mu.Unlock()

	book, err := c.open(path)

	c.mu.Lock()

	delete(c.pending, id)

	if err != nil {
		operation.err = err
		close(operation.done)
		c.mu.Unlock()

		return nil, nil, err
	}

	item := &entry{
		book:     book,
		path:     path,
		size:     size,
		modified: modified,
		lastUsed: time.Now(),
		users:    operation.users,
	}

	c.entries[id] = item
	operation.item = item

	// Closing done publishes the result to all waiters.
	close(operation.done)
	c.mu.Unlock()

	return book, c.releaseFunc(item), nil
}

// releaseFunc creates a once-only callback that decrements
// the borrower count and refreshes the last-use timestamp.
func (c *ArchiveCache) releaseFunc(item *entry) func() {
	var once sync.Once

	return func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()

			item.users--
			item.lastUsed = time.Now()
		})
	}
}

// evict closes and removes the least recently used inactive
// entry. Caller must hold the cache mutex.
func (c *ArchiveCache) evict() bool {
	var oldestID string
	var oldest *entry

	for id, item := range c.entries {
		if item.users > 0 {
			continue
		}

		if oldest == nil || item.lastUsed.Before(oldest.lastUsed) {
			oldestID = id
			oldest = item
		}
	}

	if oldest == nil {
		return false
	}

	oldest.book.Close()
	delete(c.entries, oldestID)

	return true
}

// Count returns the number of fully indexed cached archives,
// including active and idle entries but excluding pending opens.
func (c *ArchiveCache) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.entries)
}
