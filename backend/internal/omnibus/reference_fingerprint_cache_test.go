package omnibus

import (
	"image"
	"sync"
)

// ReferenceFingerprintCache bounds reference artwork processing. Callers use
// a stable content-derived key (for example an issue artwork hash), so the
// same artwork is never decoded and sampled repeatedly during one process.
type ReferenceFingerprintCache struct {
	mu     sync.Mutex
	limit  int
	values map[string]ReferenceCoverFingerprint
	order  []string
}

func NewReferenceFingerprintCache(limit int) *ReferenceFingerprintCache {
	if limit < 1 {
		limit = 1
	}
	if limit > 2048 {
		limit = 2048
	}
	return &ReferenceFingerprintCache{limit: limit, values: make(map[string]ReferenceCoverFingerprint)}
}

func (c *ReferenceFingerprintCache) GetOrBuild(key string, img image.Image) ReferenceCoverFingerprint {
	if c == nil || key == "" {
		return BuildReferenceCoverFingerprint(img)
	}
	c.mu.Lock()
	if value, ok := c.values[key]; ok {
		c.mu.Unlock()
		return value
	}
	c.mu.Unlock()
	value := BuildReferenceCoverFingerprint(img)
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.values[key]; ok {
		return existing
	}
	if len(c.order) >= c.limit {
		delete(c.values, c.order[0])
		c.order = c.order[1:]
	}
	c.values[key] = value
	c.order = append(c.order, key)
	return value
}

func (c *ReferenceFingerprintCache) Len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.values)
}
