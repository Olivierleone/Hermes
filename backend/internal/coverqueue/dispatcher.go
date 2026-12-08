package coverqueue

import (
	"context"
	"database/sql"
	"log"
	"sync"
)

// Dispatcher coordinates asynchronous library cover scheduling.
// Repeated requests for the same library are coalesced.
type Dispatcher struct {
	db      *sql.DB
	mu      sync.Mutex
	pending map[string]struct{}
	wake    chan struct{}
}

// NewDispatcher constructs a scheduling dispatcher without
// starting its background processing loop.
func NewDispatcher(db *sql.DB) *Dispatcher {
	return &Dispatcher{
		db:      db,
		pending: make(map[string]struct{}),
		wake:    make(chan struct{}, 1),
	}
}

// Request schedules a library for background reconciliation.
// This method does not perform filesystem or database operations.
func (d *Dispatcher) Request(libraryID string) {
	if libraryID == "" {
		return
	}

	d.mu.Lock()
	d.pending[libraryID] = struct{}{}
	d.mu.Unlock()

	select {
	case d.wake <- struct{}{}:
	default:
	}
}

// takePending removes and returns the currently requested
// library identities under the dispatcher mutex.
func (d *Dispatcher) takePending() []string {
	d.mu.Lock()
	defer d.mu.Unlock()

	libraries := make([]string, 0, len(d.pending))

	for id := range d.pending {
		libraries = append(libraries, id)
		delete(d.pending, id)
	}

	return libraries
}

// Run processes requested libraries until cancellation.
// Only one processing loop should run per dispatcher.
//
// Active scheduling operations finish before shutdown.
func (d *Dispatcher) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return

		case <-d.wake:
			for _, id := range d.takePending() {
				if ctx.Err() != nil {
					return
				}

				result, err := ScheduleLibrary(d.db, id)

				if err != nil {
					log.Printf(
						"Cover scheduling %s: %v",
						id, err,
					)
					continue
				}

				log.Printf(
					"Cover scheduling %s | total=%d cached=%d missing=%d queued=%d",
					id,
					result.Total,
					result.Cached,
					result.Missing,
					result.Queued,
				)
			}
		}
	}
}
