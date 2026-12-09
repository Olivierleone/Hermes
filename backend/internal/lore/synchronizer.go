package lore

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// DiscoveryInterval controls how often the configured
// lore directory is checked for new and changed packs.
const DiscoveryInterval = 5 * time.Minute

// MaxSkippedPacksPerStep bounds skipped fingerprint checks.
const MaxSkippedPacksPerStep = 32

// fileStamp stores inexpensive file metadata used to avoid
// repeatedly reading unchanged documents during a session.
type fileStamp struct {
	Size     int64
	Modified time.Time
}

// pendingPack combines a discovered pack and its observed
// file metadata.
type pendingPack struct {
	Pack  Pack
	Stamp fileStamp
}

// Synchronizer incrementally imports local lore documents.
//
// It is owned by one background worker and is not intended
// for concurrent calls.
type Synchronizer struct {
	db            *sql.DB
	root          string
	nextDiscovery time.Time
	known         map[string]fileStamp
	pending       []pendingPack
}

// NewSynchronizer validates the configured directory and
// initializes persistent lore fingerprint storage.
func NewSynchronizer(
	db *sql.DB,
	root string,
) (*Synchronizer, error) {
	absolute, err := filepath.Abs(root)

	if err != nil {
		return nil, err
	}

	info, err := os.Lstat(absolute)

	if err != nil {
		return nil, err
	}

	if !info.IsDir() ||
		info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("invalid lore directory")
	}

	if err := EnsureStorage(db); err != nil {
		return nil, err
	}

	return &Synchronizer{
		db:    db,
		root:  absolute,
		known: make(map[string]fileStamp),
	}, nil
}

// Ready reports whether discovery or a pending import
// requires another scheduling pass.
func (s *Synchronizer) Ready(now time.Time) bool {
	return len(s.pending) > 0 ||
		!now.Before(s.nextDiscovery)
}

// discover queues new or changed documents without reading
// their contents or opening any comic archives.
func (s *Synchronizer) discover(now time.Time) error {
	s.nextDiscovery = now.Add(DiscoveryInterval)

	packs, err := Discover(s.root)

	if err != nil {
		return err
	}

	present := make(map[string]bool)

	for _, pack := range packs {
		info, err := os.Lstat(pack.Path)

		if err != nil || !info.Mode().IsRegular() {
			continue
		}

		present[pack.Path] = true

		stamp := fileStamp{
			Size:     info.Size(),
			Modified: info.ModTime(),
		}

		if previous, exists := s.known[pack.Path]; exists &&
			previous.Size == stamp.Size &&
			previous.Modified.Equal(stamp.Modified) {
			continue
		}

		s.pending = append(s.pending, pendingPack{
			Pack:  pack,
			Stamp: stamp,
		})
	}

	for path := range s.known {
		if !present[path] {
			delete(s.known, path)
		}
	}

	return nil
}

// Step discovers documents when necessary and imports
// at most one pending pack.
//
// Failed documents remain eligible for a future discovery
// pass. Existing successful imports are not removed when
// their source files disappear.
func (s *Synchronizer) Step(now time.Time) (*ImportResult, error) {
	var last *ImportResult

	for i := 0; i < MaxSkippedPacksPerStep; i++ {
		result, err := s.stepOne(now)
		if err != nil {
			return nil, err
		}

		if result == nil {
			return last, nil
		}

		last = result

		if !result.Skipped {
			return result, nil
		}
	}

	return last, nil
}

// stepOne checks or imports one pending lore document.
func (s *Synchronizer) stepOne(now time.Time) (*ImportResult, error) {
	if len(s.pending) == 0 {
		if now.Before(s.nextDiscovery) {
			return nil, nil
		}

		if err := s.discover(now); err != nil {
			return nil, err
		}
	}

	if len(s.pending) == 0 {
		return nil, nil
	}

	task := s.pending[0]
	s.pending[0] = pendingPack{}
	s.pending = s.pending[1:]

	info, err := os.Lstat(task.Pack.Path)

	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() != task.Stamp.Size ||
		!info.ModTime().Equal(task.Stamp.Modified) {
		return nil, fmt.Errorf(
			"lore document changed before import",
		)
	}

	result, err := Import(s.db, task.Pack)

	if err != nil {
		return nil, err
	}

	// Recheck the file metadata before caching the stamp.
	// A changed file will be reconsidered during discovery.
	after, err := os.Lstat(task.Pack.Path)

	if err == nil &&
		after.Mode().IsRegular() &&
		os.SameFile(info, after) &&
		after.Size() == task.Stamp.Size &&
		after.ModTime().Equal(task.Stamp.Modified) {
		s.known[task.Pack.Path] = task.Stamp
	}

	return &result, nil
}
