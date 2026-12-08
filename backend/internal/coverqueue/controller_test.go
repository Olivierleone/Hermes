package coverqueue

import "testing"

// TestGenerationInitiallyEnabled verifies that generation
// is enabled by default.
func TestGenerationInitiallyEnabled(t *testing.T) {
	var controller Controller

	if controller.Paused() {
		t.Fatal("generation should be enabled by default")
	}
}

// TestGenerationPauseResume verifies manual generation controls.
func TestGenerationPauseResume(t *testing.T) {
	var controller Controller

	controller.Pause()

	if !controller.Paused() {
		t.Fatal("generation was not paused")
	}

	controller.Resume()

	if controller.Paused() {
		t.Fatal("generation did not resume")
	}
}

// TestGenerationControlsIdempotent verifies repeated pause
// and resume operations preserve the expected state.
func TestGenerationControlsIdempotent(t *testing.T) {
	var controller Controller

	controller.Pause()
	controller.Pause()

	if !controller.Paused() {
		t.Fatal("repeated pause changed state")
	}

	controller.Resume()
	controller.Resume()

	if controller.Paused() {
		t.Fatal("repeated resume changed state")
	}
}
