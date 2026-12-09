package cache

import (
	"errors"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"hermes/internal/archive"
)

// testBook implements the archive interface without disk I/O.
type testBook struct {
	closed atomic.Int32
}

func (b *testBook) PageCount() int {
	return 1
}

func (b *testBook) PageName(int) (string, error) {
	return "page.jpg", nil
}

func (b *testBook) OpenPage(int) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("image")), nil
}

func (b *testBook) Close() error {
	b.closed.Add(1)
	return nil
}

// acquireResult captures the outcome of an asynchronous acquire.
type acquireResult struct {
	book    archive.Book
	release func()
	err     error
}

// acquireAsync runs a cache acquisition independently.
func acquireAsync(
	c *ArchiveCache,
	id, path string,
	size, modified int64,
) <-chan acquireResult {
	ch := make(chan acquireResult, 1)

	go func() {
		book, release, err := c.Acquire(id, path, size, modified)
		ch <- acquireResult{book, release, err}
	}()

	return ch
}

// receiveAcquire bounds the duration of concurrency tests.
func receiveAcquire(
	t *testing.T,
	ch <-chan acquireResult,
) acquireResult {
	t.Helper()

	select {
	case result := <-ch:
		return result
	case <-time.After(3 * time.Second):
		t.Fatal("archive acquisition blocked")
		return acquireResult{}
	}
}

// waitStarted waits until an opener enters its controlled gate.
func waitStarted(t *testing.T, started <-chan struct{}) {
	t.Helper()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("archive opener did not start")
	}
}

// waitBorrowers verifies that concurrent requests have
// joined the same pending operation before it completes.
func waitBorrowers(t *testing.T, c *ArchiveCache, id string, want int) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		c.mu.Lock()
		operation := c.pending[id]
		ready := operation != nil && operation.users == want
		c.mu.Unlock()

		if ready {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatal("pending borrower count did not reach expected value")
}

func TestSlowOpenDoesNotBlockCachedArchive(t *testing.T) {
	c := NewArchiveCache(3)

	started := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once

	unblock := func() {
		once.Do(func() { close(gate) })
	}

	defer unblock()

	c.open = func(path string) (archive.Book, error) {
		if path == "slow" {
			close(started)
			<-gate
		}

		return &testBook{}, nil
	}

	cached, release, err := c.Acquire("cached", "fast", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	release()

	slow := acquireAsync(c, "slow", "slow", 1, 1)
	waitStarted(t, started)

	fast := receiveAcquire(
		t,
		acquireAsync(c, "cached", "fast", 1, 1),
	)

	if fast.err != nil || fast.book != cached {
		t.Fatal("cached archive was not independently accessible")
	}
	fast.release()

	other := receiveAcquire(
		t,
		acquireAsync(c, "other", "other", 1, 1),
	)

	if other.err != nil {
		t.Fatal(other.err)
	}
	other.release()

	unblock()

	result := receiveAcquire(t, slow)
	if result.err != nil {
		t.Fatal(result.err)
	}
	result.release()
}

func TestIdenticalConcurrentOpensShareIndex(t *testing.T) {
	c := NewArchiveCache(1)

	started := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	var calls atomic.Int32

	unblock := func() {
		once.Do(func() { close(gate) })
	}

	defer unblock()

	c.open = func(string) (archive.Book, error) {
		if calls.Add(1) == 1 {
			close(started)
		}

		<-gate
		return &testBook{}, nil
	}

	first := acquireAsync(c, "same", "same", 1, 1)
	waitStarted(t, started)

	second := acquireAsync(c, "same", "same", 1, 1)
	waitBorrowers(t, c, "same", 2)

	unblock()

	a := receiveAcquire(t, first)
	b := receiveAcquire(t, second)

	if a.err != nil || b.err != nil ||
		a.book != b.book || calls.Load() != 1 {
		t.Fatal("identical requests did not share one index")
	}

	a.release()
	a.release()

	if _, _, err := c.Acquire("other", "other", 1, 1); err == nil {
		t.Fatal("active archive was evicted")
	}

	b.release()

	_, release, err := c.Acquire("other", "other", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	release()

	if a.book.(*testBook).closed.Load() != 1 {
		t.Fatal("evicted archive was not closed exactly once")
	}
}

func TestPendingOpenReservesCapacity(t *testing.T) {
	c := NewArchiveCache(1)

	started := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once

	unblock := func() {
		once.Do(func() { close(gate) })
	}

	defer unblock()

	c.open = func(string) (archive.Book, error) {
		close(started)
		<-gate
		return &testBook{}, nil
	}

	first := acquireAsync(c, "first", "first", 1, 1)
	waitStarted(t, started)

	other := receiveAcquire(
		t,
		acquireAsync(c, "other", "other", 1, 1),
	)

	if other.err == nil {
		other.release()
		t.Fatal("pending operation did not reserve capacity")
	}

	changed := receiveAcquire(
		t,
		acquireAsync(c, "first", "first", 2, 1),
	)

	if changed.err == nil {
		changed.release()
		t.Fatal("changed pending identity was accepted")
	}

	if c.Count() != 0 {
		t.Fatal("pending archive incorrectly counted as indexed")
	}

	unblock()

	result := receiveAcquire(t, first)
	if result.err != nil {
		t.Fatal(result.err)
	}
	result.release()

	if c.Count() != 1 {
		t.Fatal("completed archive not cached")
	}
}

func TestFailedOpenReleasesPendingReservation(t *testing.T) {
	c := NewArchiveCache(1)

	started := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	var calls atomic.Int32
	expected := errors.New("test open failure")

	unblock := func() {
		once.Do(func() { close(gate) })
	}

	defer unblock()

	c.open = func(string) (archive.Book, error) {
		if calls.Add(1) == 1 {
			close(started)
			<-gate
			return nil, expected
		}

		return &testBook{}, nil
	}

	first := acquireAsync(c, "same", "same", 1, 1)
	waitStarted(t, started)

	second := acquireAsync(c, "same", "same", 1, 1)
	waitBorrowers(t, c, "same", 2)

	unblock()

	a := receiveAcquire(t, first)
	b := receiveAcquire(t, second)

	if !errors.Is(a.err, expected) ||
		!errors.Is(b.err, expected) {
		t.Fatal("opening error was not shared")
	}

	if c.Count() != 0 {
		t.Fatal("failed archive was cached")
	}

	_, release, err := c.Acquire("same", "same", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	release()

	if calls.Load() != 2 {
		t.Fatal("failed operation was not retried")
	}
}

func TestChangedArchiveRequiresRelease(t *testing.T) {
	c := NewArchiveCache(2)

	c.open = func(string) (archive.Book, error) {
		return &testBook{}, nil
	}

	first, release, err := c.Acquire("same", "same", 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := c.Acquire("same", "same", 2, 1); err == nil {
		t.Fatal("active changed archive was replaced")
	}

	release()

	second, releaseSecond, err := c.Acquire(
		"same", "same", 2, 1,
	)

	if err != nil {
		t.Fatal(err)
	}
	releaseSecond()

	if first == second {
		t.Fatal("changed archive reused stale index")
	}

	if first.(*testBook).closed.Load() != 1 {
		t.Fatal("old archive not closed")
	}
}

func TestLRUEvictionPreserved(t *testing.T) {
	c := NewArchiveCache(2)

	c.open = func(string) (archive.Book, error) {
		return &testBook{}, nil
	}

	a, releaseA, err := c.Acquire("a", "a", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	releaseA()

	b, releaseB, err := c.Acquire("b", "b", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	releaseB()

	// Assign deterministic timestamps instead of relying
	// on operating-system clock resolution.
	c.mu.Lock()
	c.entries["a"].lastUsed = time.Unix(1, 0)
	c.entries["b"].lastUsed = time.Unix(2, 0)
	c.mu.Unlock()

	_, releaseC, err := c.Acquire("c", "c", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	releaseC()

	if a.(*testBook).closed.Load() != 1 ||
		b.(*testBook).closed.Load() != 0 ||
		c.Count() != 2 {
		t.Fatal("LRU eviction behavior changed")
	}
}
