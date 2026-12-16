package omnibus

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

const metronIdentityCacheCapacity = 128

const metronIdentityCacheTTL = 30 * time.Minute

type metronIdentityCacheKey struct {
	Series string
	Year   int
	Volume int
}

type metronIdentityCacheEntry struct {
	References []MetronSeriesReference
	Expires    time.Time
	LastUsed   time.Time
}

type metronIdentityCache struct {
	mu      sync.Mutex
	entries map[metronIdentityCacheKey]metronIdentityCacheEntry
}

func identityCacheKey(
	group metronCollectionGroup,
) metronIdentityCacheKey {
	return metronIdentityCacheKey{
		Series: strings.ToLower(
			strings.Join(
				strings.Fields(group.Series), " ",
			),
		),
		Year:   group.Year,
		Volume: group.Volume,
	}
}

func (c *metronIdentityCache) get(
	key metronIdentityCacheKey,
	now time.Time,
) ([]MetronSeriesReference, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]

	if !ok {
		return nil, false
	}

	if !now.Before(entry.Expires) {
		delete(c.entries, key)
		return nil, false
	}

	entry.LastUsed = now
	c.entries[key] = entry

	return append(
		[]MetronSeriesReference(nil),
		entry.References...,
	), true
}

func (c *metronIdentityCache) put(
	key metronIdentityCacheKey,
	refs []MetronSeriesReference,
	now time.Time,
) {
	if len(refs) == 0 ||
		len(refs) > MaxMetronSeriesReferences {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.entries == nil {
		c.entries = make(
			map[metronIdentityCacheKey]metronIdentityCacheEntry,
		)
	}

	for existing, entry := range c.entries {
		if !now.Before(entry.Expires) {
			delete(c.entries, existing)
		}
	}

	if _, exists := c.entries[key]; !exists &&
		len(c.entries) >= metronIdentityCacheCapacity {

		var oldest metronIdentityCacheKey
		var oldestTime time.Time

		for existing, entry := range c.entries {
			if oldestTime.IsZero() ||
				entry.LastUsed.Before(oldestTime) {

				oldest = existing
				oldestTime = entry.LastUsed
			}
		}

		delete(c.entries, oldest)
	}

	c.entries[key] = metronIdentityCacheEntry{
		References: append(
			[]MetronSeriesReference(nil), refs...,
		),
		Expires:  now.Add(metronIdentityCacheTTL),
		LastUsed: now,
	}
}

// cachedIdentitySeries caches only complete and
// unambiguous series identities.
//
// Network calls never hold the cache mutex.
// Failed and ambiguous resolutions are not cached.
func (p *MetronHashProvider) cachedIdentitySeries(
	ctx context.Context,
	group metronCollectionGroup,
) ([]MetronSeriesReference, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	key := identityCacheKey(group)

	if refs, ok := p.identityCache.get(
		key, time.Now(),
	); ok {
		return refs, nil
	}

	ids, err := p.searchCollectionSeries(ctx, group)

	if err != nil {
		return nil, err
	}

	var selected []MetronSeriesReference
	matches := 0

	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		refs, err := p.ListSeriesReferences(ctx, id)

		if err != nil {
			return nil, err
		}

		if !matchesMetronCollectionSeries(
			refs, group,
		) {
			continue
		}

		matches++

		if matches > 1 {
			return nil, fmt.Errorf(
				"ambiguous standalone series identity",
			)
		}

		selected = refs
	}

	if matches != 1 || len(selected) == 0 {
		return nil, fmt.Errorf(
			"unresolved standalone series identity",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	p.identityCache.put(
		key, selected, time.Now(),
	)

	return selected, nil
}

// clear invalidates cached catalog snapshots.
// Subsequent resolutions must retrieve fresh evidence.
func (c *metronIdentityCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = nil
}
