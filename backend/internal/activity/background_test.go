package activity

import "testing"

// TestBackgroundCoordinator verifies concurrent cover
// generation and exclusive metadata extraction.
func TestBackgroundCoordinator(t *testing.T) {
	var c BackgroundCoordinator

	if !c.TryBeginCover() || !c.TryBeginCover() {
		t.Fatal("concurrent cover workers rejected")
	}

	if c.TryBeginMetadata() {
		t.Fatal("metadata competed with cover workers")
	}

	c.EndCover()

	if c.TryBeginMetadata() {
		t.Fatal("metadata started with an active cover")
	}

	c.EndCover()

	if !c.TryBeginMetadata() {
		t.Fatal("idle coordinator rejected metadata")
	}

	if c.TryBeginCover() {
		t.Fatal("cover competed with metadata extraction")
	}

	if c.TryBeginMetadata() {
		t.Fatal("concurrent metadata extraction accepted")
	}

	c.EndMetadata()

	if !c.TryBeginCover() {
		t.Fatal("cover generation did not resume")
	}

	c.EndCover()
}
