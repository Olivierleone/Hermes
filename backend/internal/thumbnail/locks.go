package thumbnail

import "sync"

// lockEntry stores a mutex and the number of callers using
// or waiting for the same cover identity.
type lockEntry struct {
	mutex sync.Mutex
	refs  int
}

// KeyedLocks coordinates generation of individual covers.
// Unrelated covers can be generated independently.
// Idle lock entries are removed automatically.
type KeyedLocks struct {
	mutex   sync.Mutex
	entries map[string]*lockEntry
}

// Acquire locks the specified cover identity and returns
// an idempotent release function.
//
// Callers must release the lock when generation completes.
func (k *KeyedLocks) Acquire(key string) func() {
	k.mutex.Lock()

	if k.entries == nil {
		k.entries = make(map[string]*lockEntry)
	}

	entry := k.entries[key]

	if entry == nil {
		entry = &lockEntry{}
		k.entries[key] = entry
	}

	entry.refs++

	k.mutex.Unlock()

	entry.mutex.Lock()

	var once sync.Once

	return func() {
		once.Do(func() {
			entry.mutex.Unlock()

			k.mutex.Lock()
			defer k.mutex.Unlock()

			entry.refs--

			if entry.refs == 0 {
				delete(k.entries, key)
			}
		})
	}
}
