package rardecode

import "errors"

var ErrHermesEntryLimit = errors.New(
	"rardecode: archive entry limit exceeded",
)

// checkHermesEntryLimit bounds the number of retained
// archive entries during enumeration.
func checkHermesEntryLimit(count int) error {
	if count < 0 || count >= hermesMaxEntries {
		return ErrHermesEntryLimit
	}

	return nil
}
