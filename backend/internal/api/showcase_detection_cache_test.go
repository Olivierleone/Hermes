package api

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"hermes/internal/metadata"
)

func detectionFixture() metadata.ShowcaseCandidate {
	return metadata.ShowcaseCandidate{
		Surface:        "back",
		SourcePage:     847,
		Filename:       "page-847.jpg",
		Evidence:       "ocr_collection",
		ReviewRequired: true,
	}
}

func TestShowcaseDetectionCacheHit(t *testing.T) {
	var cache showcaseDetectionCache

	key := showcaseDetectionKey{
		BookID: "book", Modified: 100, Size: 200,
	}

	expected := detectionFixture()

	if _, ok := cache.get(key); ok {
		t.Fatal("empty cache returned a hit")
	}

	cache.put(key, expected)

	actual, ok := cache.get(key)

	if !ok || actual != expected {
		t.Fatalf("unexpected cache result: %+v", actual)
	}
}

func TestShowcaseDetectionCacheFingerprint(t *testing.T) {
	var cache showcaseDetectionCache

	original := showcaseDetectionKey{
		BookID: "book", Modified: 100, Size: 200,
	}

	cache.put(original, detectionFixture())

	changed := original
	changed.Modified++

	if _, ok := cache.get(changed); ok {
		t.Fatal("modified archive reused stale detection")
	}

	resized := original
	resized.Size++

	if _, ok := cache.get(resized); ok {
		t.Fatal("changed archive size reused stale detection")
	}

	cache.put(changed, detectionFixture())

	if _, ok := cache.get(original); ok {
		t.Fatal("obsolete fingerprint was retained")
	}
}

func TestShowcaseDetectionCacheExpiration(t *testing.T) {
	var cache showcaseDetectionCache

	key := showcaseDetectionKey{BookID: "expired"}

	cache.put(key, detectionFixture())

	entry := cache.entries[key]
	entry.expires = time.Now().Add(-time.Second)
	cache.entries[key] = entry

	if _, ok := cache.get(key); ok {
		t.Fatal("expired entry returned a hit")
	}

	if len(cache.entries) != 0 {
		t.Fatal("expired entry was not removed")
	}
}

func TestShowcaseDetectionCacheCapacity(t *testing.T) {
	var cache showcaseDetectionCache

	for i := 0; i < showcaseDetectionCacheLimit+20; i++ {
		key := showcaseDetectionKey{
			BookID: fmt.Sprintf("book-%d", i),
		}

		cache.put(key, detectionFixture())
	}

	if len(cache.entries) != showcaseDetectionCacheLimit {
		t.Fatalf("unexpected capacity: %d", len(cache.entries))
	}
}

func TestShowcaseDetectionCacheLRU(t *testing.T) {
	var cache showcaseDetectionCache

	for i := 0; i < showcaseDetectionCacheLimit; i++ {
		key := showcaseDetectionKey{
			BookID: fmt.Sprintf("book-%d", i),
		}

		cache.put(key, detectionFixture())

		entry := cache.entries[key]
		entry.accessed = time.Now().Add(
			-time.Duration(showcaseDetectionCacheLimit-i) * time.Second,
		)
		cache.entries[key] = entry
	}

	first := showcaseDetectionKey{BookID: "book-0"}
	second := showcaseDetectionKey{BookID: "book-1"}

	cache.get(first)

	cache.put(
		showcaseDetectionKey{BookID: "new"},
		detectionFixture(),
	)

	if _, ok := cache.get(first); !ok {
		t.Fatal("recently accessed entry was evicted")
	}

	if _, ok := cache.get(second); ok {
		t.Fatal("least recently accessed entry was retained")
	}
}

func TestShowcaseDetectionCacheConcurrent(t *testing.T) {
	var cache showcaseDetectionCache
	var wg sync.WaitGroup

	for i := 0; i < 16; i++ {
		wg.Add(1)

		go func(worker int) {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				key := showcaseDetectionKey{
					BookID: fmt.Sprintf("%d-%d", worker, j),
				}

				cache.put(key, detectionFixture())
				cache.get(key)
			}
		}(i)
	}

	wg.Wait()

	if len(cache.entries) > showcaseDetectionCacheLimit {
		t.Fatal("concurrent operations exceeded cache capacity")
	}
}
