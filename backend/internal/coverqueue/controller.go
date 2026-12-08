package coverqueue

import "sync/atomic"

// Controller manages manual background generation controls.
// Its zero value allows generation to proceed.
type Controller struct {
	paused atomic.Bool
}

// Generation is the shared process-wide generation controller.
var Generation Controller

// Pause prevents workers from claiming new generation jobs.
// Already-running jobs are allowed to finish.
func (c *Controller) Pause() {
	c.paused.Store(true)
}

// Resume allows workers to claim pending generation jobs.
func (c *Controller) Resume() {
	c.paused.Store(false)
}

// Paused reports whether generation has been manually paused.
func (c *Controller) Paused() bool {
	return c.paused.Load()
}
