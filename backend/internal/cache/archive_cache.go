package cache

import (
	"fmt"
	"sync"
	"time"

	"hermes/internal/archive"
)

type entry struct {
	book     *archive.CBZ
	path     string
	size     int64
	modified int64
	lastUsed time.Time
	users    int
}

type ArchiveCache struct {
	mu      sync.Mutex
	entries map[string]*entry
	maxOpen int
}

func NewArchiveCache(maxOpen int) *ArchiveCache {
	if maxOpen < 1 {
		maxOpen = 16
	}

	return &ArchiveCache{
		entries: make(map[string]*entry),
		maxOpen: maxOpen,
	}
}

func (c *ArchiveCache) Acquire(
	id string,
	path string,
	size int64,
	modified int64,
) (*archive.CBZ, func(), error) {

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

	book, err := archive.OpenCBZ(path)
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

func (c *ArchiveCache) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.entries)
}
