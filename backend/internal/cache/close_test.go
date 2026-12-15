package cache

import (
	"hermes/internal/archive"
	"testing"
)

func TestArchiveCacheClose(t *testing.T) {
	c := NewArchiveCache(2)
	fixture := &testBook{}

	c.open = func(string) (archive.Book, error) {
		return fixture, nil
	}

	_, release, err := c.Acquire(
		"test", "fixture.cbz", 1, 1,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	if err := c.Close(); err == nil {
		t.Fatal("Closed cache with active borrower")
	}

	if fixture.closed.Load() != 0 {
		t.Fatal("Active archive prematurely closed")
	}

	release()

	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	if fixture.closed.Load() != 1 ||
		c.Count() != 0 {
		t.Fatal("Archive cleanup incomplete")
	}

	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	if fixture.closed.Load() != 1 {
		t.Fatal("Archive closed more than once")
	}

	t.Log("Active borrowers protected.")
	t.Log("Idle archives released.")
	t.Log("Repeated cleanup is safe.")
}
