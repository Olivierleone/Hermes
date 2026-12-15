package omnibus

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"os"
	"sync"
)

const (
	MaxReferenceArtworkBytes    = 4 << 20
	MaxReferenceArtworkItems    = 512
	ReferenceFingerprintVersion = "reference-cover-v1"
)

// ReferenceArtwork is provider-owned artwork associated with an existing
// canonical issue identity. It is never an administrator override and never
// contains a path into a local comic archive.
type ReferenceArtwork struct {
	IssueID       string `json:"issueId"`
	VariantOfID   string `json:"variantOfId,omitempty"`
	Source        string `json:"source"`
	SourceVersion string `json:"sourceVersion,omitempty"`
	SourceURL     string `json:"sourceUrl"`
	// CoverHash is optional metadata from a provider. A hash-only provider may
	// use the separate CoverHashReference path without downloading artwork.
	CoverHash          string                    `json:"coverHash,omitempty"`
	CoverHashAlgorithm string                    `json:"coverHashAlgorithm,omitempty"`
	ETag               string                    `json:"etag,omitempty"`
	SHA256             string                    `json:"sha256"`
	Width              int                       `json:"width"`
	Height             int                       `json:"height"`
	Fingerprint        ReferenceCoverFingerprint `json:"fingerprint"`
	Algorithm          string                    `json:"algorithm"`
	Data               []byte                    `json:"-"`
}

// ReferenceArtworkProvider is deliberately narrow. A provider implementation
// owns authentication, licensing, attribution and rate-limit compliance; the
// manager below only enforces Hermes' bounds and provenance checks.
type ReferenceArtworkProvider interface {
	Fetch(context.Context, IssueReference) (ReferenceArtwork, error)
}

// ReferenceArtworkCache is optional. Hermes does not assume that a provider
// permits persistent image storage; a provider can supply a compliant cache or
// leave caching in memory only.
type ReferenceArtworkCache interface {
	Get(context.Context, string) (ReferenceArtwork, bool, error)
	Put(context.Context, string, ReferenceArtwork) error
	Invalidate(context.Context, string) error
}

// MemoryReferenceArtworkCache is a bounded, process-local cache suitable for
// validation and providers that prohibit persistent storage.
type MemoryReferenceArtworkCache struct {
	mu       sync.Mutex
	maxItems int
	maxBytes int64
	bytes    int64
	values   map[string]ReferenceArtwork
	order    []string
}

func NewMemoryReferenceArtworkCache(maxItems int, maxBytes int64) *MemoryReferenceArtworkCache {
	if maxItems < 1 || maxItems > MaxReferenceArtworkItems {
		maxItems = MaxReferenceArtworkItems
	}
	if maxBytes < 1 || maxBytes > 256<<20 {
		maxBytes = 64 << 20
	}
	return &MemoryReferenceArtworkCache{maxItems: maxItems, maxBytes: maxBytes, values: make(map[string]ReferenceArtwork)}
}

func (c *MemoryReferenceArtworkCache) Get(_ context.Context, key string) (ReferenceArtwork, bool, error) {
	if c == nil {
		return ReferenceArtwork{}, false, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.values[key]
	return value, ok, nil
}

func (c *MemoryReferenceArtworkCache) Put(_ context.Context, key string, value ReferenceArtwork) error {
	if c == nil || key == "" {
		return nil
	}
	if int64(len(value.Data)) > c.maxBytes {
		return fmt.Errorf("reference artwork cache item exceeds limit")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if old, ok := c.values[key]; ok {
		c.bytes -= int64(len(old.Data))
	}
	delete(c.values, key)
	for c.bytes+int64(len(value.Data)) > c.maxBytes || len(c.values) >= c.maxItems {
		if len(c.order) == 0 {
			break
		}
		oldKey := c.order[0]
		c.order = c.order[1:]
		if old, ok := c.values[oldKey]; ok {
			c.bytes -= int64(len(old.Data))
			delete(c.values, oldKey)
		}
	}
	c.values[key] = value
	c.order = append(c.order, key)
	c.bytes += int64(len(value.Data))
	return nil
}

func (c *MemoryReferenceArtworkCache) Invalidate(_ context.Context, key string) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if old, ok := c.values[key]; ok {
		c.bytes -= int64(len(old.Data))
		delete(c.values, key)
	}
	return nil
}

// ReferenceArtworkManager retrieves independent artwork with bounded
// concurrency, retries and validation. It never contacts a provider unless a
// caller explicitly supplies one.
type ReferenceArtworkManager struct {
	Provider    ReferenceArtworkProvider
	Cache       ReferenceArtworkCache
	Concurrency int
	Retries     int
}

func (m ReferenceArtworkManager) Resolve(ctx context.Context, references []IssueReference) ([]ReferenceArtwork, error) {
	if m.Provider == nil {
		return nil, fmt.Errorf("reference artwork provider unavailable")
	}
	concurrency := m.Concurrency
	if concurrency < 1 || concurrency > 8 {
		concurrency = 2
	}
	retries := m.Retries
	if retries < 0 || retries > 3 {
		retries = 2
	}
	type result struct {
		value ReferenceArtwork
		err   error
	}
	keys := make(map[string]IssueReference)
	for _, reference := range references {
		key := reference.ID
		if key == "" {
			continue
		}
		if _, exists := keys[key]; !exists {
			keys[key] = reference
		}
	}
	jobs := make(chan IssueReference)
	results := make(chan result, len(keys))
	var workers sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for reference := range jobs {
				value, err := m.resolveOne(ctx, reference, retries)
				results <- result{value: value, err: err}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, reference := range keys {
			select {
			case jobs <- reference:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		workers.Wait()
		close(results)
	}()
	artwork := make([]ReferenceArtwork, 0, len(keys))
	for item := range results {
		if item.err != nil {
			return nil, item.err
		}
		artwork = append(artwork, item.value)
	}
	return artwork, nil
}

func (m ReferenceArtworkManager) resolveOne(ctx context.Context, reference IssueReference, retries int) (ReferenceArtwork, error) {
	key := reference.ID
	if m.Cache != nil {
		if value, ok, err := m.Cache.Get(ctx, key); err != nil {
			return ReferenceArtwork{}, err
		} else if ok {
			return validateReferenceArtwork(reference, value)
		}
	}
	var last error
	for attempt := 0; attempt <= retries; attempt++ {
		if err := ctx.Err(); err != nil {
			return ReferenceArtwork{}, err
		}
		value, err := m.Provider.Fetch(ctx, reference)
		if err == nil {
			value, err = validateReferenceArtwork(reference, value)
		}
		if err == nil {
			if m.Cache != nil {
				if cacheErr := m.Cache.Put(ctx, key, value); cacheErr != nil {
					return ReferenceArtwork{}, cacheErr
				}
			}
			return value, nil
		}
		last = err
	}
	return ReferenceArtwork{}, last
}

func validateReferenceArtwork(reference IssueReference, value ReferenceArtwork) (ReferenceArtwork, error) {
	if value.IssueID != reference.ID ||
		(value.VariantOfID != "" && reference.VariantOfID != "" && value.VariantOfID != reference.VariantOfID) ||
		value.Source == "" || value.SourceURL == "" {
		return ReferenceArtwork{}, fmt.Errorf("reference artwork provenance mismatch")
	}
	if value.CoverHash != "" {
		normalized, err := NormalizeCoverHash(value.CoverHash)
		if err != nil || value.CoverHashAlgorithm != MetronCoverHashAlgorithm {
			return ReferenceArtwork{}, fmt.Errorf("reference artwork cover hash invalid")
		}
		value.CoverHash = normalized
	}
	if len(value.Data) == 0 || len(value.Data) > MaxReferenceArtworkBytes {
		return ReferenceArtwork{}, fmt.Errorf("reference artwork size exceeds limit")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(value.Data))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 || int64(config.Width)*int64(config.Height) > 16_000_000 {
		return ReferenceArtwork{}, fmt.Errorf("reference artwork dimensions invalid")
	}
	value.Width, value.Height = config.Width, config.Height
	hash := sha256.Sum256(value.Data)
	value.SHA256 = hex.EncodeToString(hash[:])
	value.Algorithm = ReferenceFingerprintVersion
	if len(value.Fingerprint.VisualFingerprints) == 0 {
		decoded, _, err := image.Decode(bytes.NewReader(value.Data))
		if err != nil {
			return ReferenceArtwork{}, fmt.Errorf("decode reference artwork: %w", err)
		}
		value.Fingerprint = BuildReferenceCoverFingerprint(decoded)
	}
	return value, nil
}

// AttachReferenceArtwork copies only bounded provenance and descriptors into
// the existing canonical references. It does not persist or expose image data.
func AttachReferenceArtwork(references []IssueReference, artwork []ReferenceArtwork) []IssueReference {
	byID := make(map[string]ReferenceArtwork, len(artwork))
	for _, item := range artwork {
		byID[item.IssueID] = item
	}
	result := append([]IssueReference(nil), references...)
	for index := range result {
		item, ok := byID[result[index].ID]
		if !ok {
			continue
		}
		result[index].ReferenceURL = item.SourceURL
		result[index].CoverHash = item.CoverHash
		result[index].CoverHashAlgorithm = item.CoverHashAlgorithm
		result[index].VisualFingerprints = append([]uint64(nil), item.Fingerprint.VisualFingerprints...)
		result[index].LayoutFingerprint = append([]uint8(nil), item.Fingerprint.LayoutFingerprint...)
		result[index].ColorFingerprint = append([]uint8(nil), item.Fingerprint.ColorFingerprint...)
		if len(result[index].VisualFingerprints) > 0 {
			result[index].VisualFingerprint = result[index].VisualFingerprints[0]
		}
	}
	return result
}

// StaticReferenceArtworkProvider is a deterministic fixture provider for
// independent evaluation. It is not a production network adapter.
type StaticReferenceArtworkProvider struct {
	Items map[string]ReferenceArtwork
}

func (p StaticReferenceArtworkProvider) Fetch(_ context.Context, reference IssueReference) (ReferenceArtwork, error) {
	value, ok := p.Items[reference.ID]
	if !ok {
		return ReferenceArtwork{}, os.ErrNotExist
	}
	return value, nil
}
