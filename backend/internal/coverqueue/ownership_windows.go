//go:build windows

package coverqueue

import (
	"fmt"
	"os"
	"sync"

	"golang.org/x/sys/windows"
)

// AcquireOwnership acquires an exclusive Windows file lock
// for the persistent cover queue.
//
// Windows releases the lock when the owning handle closes
// or the Hermes process terminates.
func AcquireOwnership(databasePath string) (func(), error) {
	file, err := os.OpenFile(
		databasePath+".coverqueue.lock",
		os.O_CREATE|os.O_RDWR,
		0600,
	)

	if err != nil {
		return nil, err
	}

	handle := windows.Handle(file.Fd())
	var overlapped windows.Overlapped

	err = windows.LockFileEx(
		handle,
		windows.LOCKFILE_EXCLUSIVE_LOCK|
			windows.LOCKFILE_FAIL_IMMEDIATELY,
		0,
		1,
		0,
		&overlapped,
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
			windows.UnlockFileEx(
				handle, 0, 1, 0, &overlapped,
			)
			file.Close()
		})
	}, nil
}
