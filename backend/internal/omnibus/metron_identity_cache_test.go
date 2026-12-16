package omnibus

import (
	"fmt"
	"testing"
	"time"
)

func TestMetronIdentityCache(t *testing.T) {
	var cache metronIdentityCache

	now := time.Now()

	key := metronIdentityCacheKey{
		Series: "ultimate spider-man",
		Year:   2000,
		Volume: 1,
	}

	refs := []MetronSeriesReference{
		{
			MetronID: 73959,
			Number:   "1",
		},
		{
			MetronID: 73960,
			Number:   "2",
		},
	}

	if _, ok := cache.get(key, now); ok {
		t.Fatal("unexpected empty cache hit")
	}

	cache.put(key, refs, now)

	refs[0].MetronID = 1

	result, ok := cache.get(key, now)

	if !ok ||
		len(result) != 2 ||
		result[0].MetronID != 73959 {
		t.Fatal("cache did not preserve original references")
	}

	result[0].MetronID = 2

	result, ok = cache.get(key, now)

	if !ok || result[0].MetronID != 73959 {
		t.Fatal("caller mutated cached references")
	}

	different := key
	different.Volume = 2

	if _, ok := cache.get(different, now); ok {
		t.Fatal("different volumes shared cache entries")
	}

	if _, ok := cache.get(
		key, now.Add(metronIdentityCacheTTL),
	); ok {
		t.Fatal("expired identity was reused")
	}

	for i := 0; i < metronIdentityCacheCapacity+20; i++ {
		cache.put(
			metronIdentityCacheKey{
				Series: fmt.Sprintf("series-%d", i),
				Year:   2000,
				Volume: 1,
			},
			refs,
			now.Add(time.Duration(i)*time.Millisecond),
		)
	}

	if len(cache.entries) > metronIdentityCacheCapacity {
		t.Fatal("identity cache exceeded capacity")
	}

	t.Log("Cache identity isolation passed.")
	t.Log("Expiration and capacity enforcement passed.")
	t.Log("Cached references protected from mutation.")
}

func TestMetronIdentityCacheInvalidation(t *testing.T) {
	var cache metronIdentityCache

	now := time.Now()

	key := metronIdentityCacheKey{
		Series: "ultimate spider-man",
		Year:   2000,
		Volume: 1,
	}

	refs := []MetronSeriesReference{
		{
			MetronID: 73959,
			Number:   "1",
		},
	}

	cache.put(key, refs, now)

	if _, ok := cache.get(key, now); !ok {
		t.Fatal("expected populated cache")
	}

	cache.clear()

	if _, ok := cache.get(key, now); ok {
		t.Fatal("invalidated identity reused")
	}

	cache.put(key, refs, now)

	if _, ok := cache.get(key, now); !ok {
		t.Fatal("cache could not recover after invalidation")
	}

	t.Log("Explicit identity cache invalidation passed.")
}
