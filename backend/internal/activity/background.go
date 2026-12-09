package activity

import "sync"

// BackgroundCoordinator prevents metadata extraction
// from competing with active background cover generation.
type BackgroundCoordinator struct {
	mu       sync.Mutex
	covers   int
	metadata bool
}

// Background coordinates process-wide background archive access.
var Background BackgroundCoordinator

// TryBeginCover reserves a cover generation slot unless
// metadata extraction is currently active.
func (c *BackgroundCoordinator) TryBeginCover() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.metadata {
		return false
	}

	c.covers++
	return true
}

// EndCover releases an acquired cover generation slot.
func (c *BackgroundCoordinator) EndCover() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.covers--
}

// TryBeginMetadata reserves exclusive background archive
// access when no cover or metadata task is active.
func (c *BackgroundCoordinator) TryBeginMetadata() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.metadata || c.covers > 0 {
		return false
	}

	c.metadata = true
	return true
}

// EndMetadata releases exclusive metadata extraction access.
func (c *BackgroundCoordinator) EndMetadata() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.metadata = false
}
