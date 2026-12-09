package archive

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/nwaples/rardecode/v2"
)

// PrepareRARIndex performs a single archive listing at most.
// Retry records affect background preparation only, never
// interactive reading.
func PrepareRARIndex(filename string) error {
	retryPath, err := rarRetryPath(filename)

	if err != nil {
		return err
	}

	before, err := os.Stat(filename)

	if err != nil {
		return err
	}

	// Confirm the captured retry key still represents
	// the archive about to be examined.
	currentPath, err := rarRetryPath(filename)

	if err != nil || currentPath != retryPath {
		return fmt.Errorf("archive fingerprint changed")
	}

	unchanged := func() bool {
		after, err := os.Stat(filename)

		if err != nil ||
			!os.SameFile(before, after) ||
			before.Size() != after.Size() ||
			!before.ModTime().Equal(after.ModTime()) ||
			persistentRARIdentity(before) != persistentRARIdentity(after) {
			return false
		}

		current, err := rarRetryPath(filename)

		return err == nil && current == retryPath
	}

	deferRetry := func(reason string) error {
		if !unchanged() {
			return fmt.Errorf("archive changed during preparation")
		}

		return saveRARRetryAtPath(
			retryPath, reason, time.Now(),
		)
	}

	if RARIndexPresent(filename) {
		return nil
	}

	format, detectErr := DetectFormat(filename)

	if detectErr == nil && format == "cbz" {
		return deferRetry(RARRetryZIP)
	}

	var outcome error

	_, readErr := listCBRFilesWithOutcome(
		filename, &outcome,
	)

	if !unchanged() {
		return fmt.Errorf("archive changed during preparation")
	}

	if readErr == nil && RARIndexPresent(filename) {
		// Remove only the retry record associated with
		// the exact fingerprint examined above.
		_ = os.Remove(retryPath)

		return nil
	}

	reason := RARRetryTemporary

	if errors.Is(
		outcome, rardecode.ErrHermesIndexUnsupported,
	) {
		reason = RARRetryUnsupported
	}

	if err := deferRetry(reason); err != nil {
		return fmt.Errorf(
			"save retry state: %w", err,
		)
	}

	if readErr != nil {
		return readErr
	}

	if outcome != nil {
		return outcome
	}

	return fmt.Errorf("persistent RAR index unavailable")
}
