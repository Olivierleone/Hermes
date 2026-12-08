// Package cache manages shared indexed archive lifetimes.
package cache

import (
	"fmt"
	"sync"
	"time"

	"hermes/internal/archive"
)

// entry stores an indexed archive, file identity, last-use timestamp and active borrower count.
type entry struct {
	book     archive.Book
	path     string
	size     int64
	modified int64
	lastUsed time.Time
	users    int
}

// ArchiveCache maintains a mutex-protected bounded cache of indexed archives. Active entries are protected against eviction.
type ArchiveCache struct {
	mu      sync.Mutex
	entries map[string]*entry
	maxOpen int
}

// NewArchiveCache creates an empty cache with maxOpen capacity, defaulting to 16 for nonpositive values.
func NewArchiveCache(maxOpen int) *ArchiveCache {
	if maxOpen < 1 {
		maxOpen = 16
	}

	return &ArchiveCache{
		entries: make(map[string]*entry),
		maxOpen: maxOpen,
	}
}

// Acquire returns an archive and an idempotent release callback for the supplied ID and file identity. Reuses unchanged entries and evicts inactive entries as needed. Holds the cache mutex during archive opening; returns an error if all entries are busy or a changed archive is in use. Call release after closing page streams.
func (c *ArchiveCache) Acquire(
	id string,
	path string,
	size int64,
	modified int64,
) (archive.Book, func(), error) {

	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, ok := c.entries[id]; ok {
		if existing.path == path &&
			existing.size == size &&
			existing.modified == modified {

			existing.users++
			existing.lastUsed = time.Now()

			return existing.book, c.releaseFunc(existing), nil
		}

		if existing.users > 0 {
			return nil, nil, fmt.Errorf("archive is currently in use")
		}

		existing.book.Close()
		delete(c.entries, id)
	}

	if len(c.entries) >= c.maxOpen {
		if !c.evict() {
			return nil, nil, fmt.Errorf("archive cache is busy")
		}
	}

	book, err := archive.Open(path)
	if err != nil {
		return nil, nil, err
	}

	item := &entry{
		book:     book,
		path:     path,
		size:     size,
		modified: modified,
		lastUsed: time.Now(),
		users:    1,
	}

	c.entries[id] = item

	return book, c.releaseFunc(item), nil
}

// releaseFunc creates a once-only callback that decrements the borrower count and refreshes last-use time under the cache mutex.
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

// evict closes and removes the least recently used inactive entry. Returns false if none is available. Caller must hold the cache mutex.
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

// Count returns the current number of cached entries under the mutex, including active and idle entries.
func (c *ArchiveCache) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.entries)
}
