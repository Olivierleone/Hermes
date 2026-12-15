package omnibus

import "sync"

// MetronRuntime owns one provider and preserves its request
// budget across credential changes and enable/disable cycles.
type MetronRuntime struct {
	mu       sync.RWMutex
	provider *MetronHashProvider
	limiter  *metronLimiter
}

func (m *MetronRuntime) Configure(config MetronConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !config.Enabled {
		m.provider = nil
		return nil
	}

	provider, err := NewMetronHashProvider(config)
	if err != nil {
		return err
	}

	if m.limiter == nil {
		m.limiter = provider.limiter
	} else {
		provider.limiter = m.limiter
	}

	m.provider = provider
	return nil
}

func (m *MetronRuntime) Provider() (*MetronHashProvider, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.provider == nil {
		return nil, ErrMetronDisabled
	}

	return m.provider, nil
}
