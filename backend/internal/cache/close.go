package cache

import (
	"errors"
	"fmt"
)

// Close releases all cached archives when no active
// borrowers or pending indexing operations remain.
func (c *ArchiveCache) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.pending) != 0 {
		return fmt.Errorf("archive cache has pending opens")
	}

	for _, item := range c.entries {
		if item.users != 0 {
			return fmt.Errorf("archive cache has active borrowers")
		}
	}

	var result error

	for id, item := range c.entries {
		result = errors.Join(result, item.book.Close())
		delete(c.entries, id)
	}

	return result
}
