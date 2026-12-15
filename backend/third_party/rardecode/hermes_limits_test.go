package rardecode

import (
	"errors"
	"testing"
)

func TestHermesArchiveEntryLimit(t *testing.T) {
	for _, count := range []int{0, 100, 1000, 19999} {
		if err := checkHermesEntryLimit(count); err != nil {
			t.Fatalf("Valid entry count rejected: %d", count)
		}
	}

	for _, count := range []int{-1, 20000, 20001, 1000000} {
		if !errors.Is(
			checkHermesEntryLimit(count),
			ErrHermesEntryLimit,
		) {
			t.Fatalf("Invalid entry count accepted: %d", count)
		}
	}

	t.Log("Normal archive entry counts accepted.")
	t.Log("Excessive archive entry counts rejected.")
	t.Log("RAR ENTRY LIMIT SECURITY PASSED")
}
