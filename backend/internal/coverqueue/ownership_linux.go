//go:build linux

package coverqueue

import (
	"fmt"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

// AcquireOwnership acquires an exclusive operating-system
// lock for the persistent cover queue.
//
// The lock is automatically released if Hermes terminates.
// The lock file itself remains on disk to preserve its identity.
func AcquireOwnership(databasePath string) (func(), error) {
	file, err := os.OpenFile(
		databasePath+".coverqueue.lock",
		os.O_CREATE|os.O_RDWR,
		0600,
	)

	if err != nil {
		return nil, err
	}

	err = unix.Flock(
		int(file.Fd()),
		unix.LOCK_EX|unix.LOCK_NB,
	)

	if err != nil {
		file.Close()
		return nil, fmt.Errorf(
			"cover queue ownership unavailable: %w", err,
		)
	}

	var once sync.Once

	return func() {
		once.Do(func() {
			unix.Flock(int(file.Fd()), unix.LOCK_UN)
			file.Close()
		})
	}, nil
}
