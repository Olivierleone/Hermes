package api

import (
	"sync"
	"time"

	"hermes/internal/metadata"
)

const (
	showcaseDetectionCacheLimit = 128
	showcaseDetectionCacheTTL   = 30 * time.Minute
)

type showcaseDetectionKey struct {
	BookID   string
	Modified int64
	Size     int64
}

type showcaseDetectionEntry struct {
	candidate metadata.ShowcaseCandidate
	expires   time.Time
	accessed  time.Time
}

type showcaseDetectionCache struct {
	mu      sync.Mutex
	entries map[showcaseDetectionKey]showcaseDetectionEntry
}

func (c *showcaseDetectionCache) get(
	key showcaseDetectionKey,
) (metadata.ShowcaseCandidate, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]

	if !ok {
		return metadata.ShowcaseCandidate{}, false
	}

	now := time.Now()

	if !now.Before(entry.expires) {
		delete(c.entries, key)
		return metadata.ShowcaseCandidate{}, false
	}

	entry.accessed = now
	c.entries[key] = entry

	return entry.candidate, true
}

func (c *showcaseDetectionCache) put(
	key showcaseDetectionKey,
	candidate metadata.ShowcaseCandidate,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.entries == nil {
		c.entries = make(
			map[showcaseDetectionKey]showcaseDetectionEntry,
		)
	}

	now := time.Now()

	for existing, entry := range c.entries {
		if !now.Before(entry.expires) ||
			(existing.BookID == key.BookID && existing != key) {
			delete(c.entries, existing)
		}
	}

	if _, exists := c.entries[key]; !exists &&
		len(c.entries) >= showcaseDetectionCacheLimit {

		var oldestKey showcaseDetectionKey
		var oldestTime time.Time

		for existing, entry := range c.entries {
			if oldestTime.IsZero() ||
				entry.accessed.Before(oldestTime) {
				oldestKey = existing
				oldestTime = entry.accessed
			}
		}

		delete(c.entries, oldestKey)
	}

	c.entries[key] = showcaseDetectionEntry{
		candidate: candidate,
		expires:   now.Add(showcaseDetectionCacheTTL),
		accessed:  now,
	}
}
