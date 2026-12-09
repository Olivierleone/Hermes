package archive

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const rarRetryVersion = 1
const maxRARRetryBytes = 4096

const (
	RARRetryZIP         = "zip"
	RARRetryUnsupported = "unsupported"
	RARRetryTemporary   = "temporary"
)

type rarRetryRecord struct {
	Version    int    `json:"version"`
	Reason     string `json:"reason"`
	RetryAfter int64  `json:"retryAfter"`
}

func rarRetryPath(filename string) (string, error) {
	directory := os.Getenv("HERMES_RAR_INDEX_DIR")

	if directory == "" {
		return "", fmt.Errorf("RAR index storage disabled")
	}

	if err := os.MkdirAll(directory, 0700); err != nil {
		return "", err
	}

	directoryInfo, err := os.Lstat(directory)

	if err != nil ||
		!directoryInfo.IsDir() ||
		directoryInfo.Mode()&os.ModeSymlink != 0 ||
		!privateRARIndexDirectory(directoryInfo) {
		return "", fmt.Errorf("invalid RAR index directory")
	}

	absolute, err := filepath.Abs(filename)

	if err != nil {
		return "", err
	}

	info, err := os.Stat(absolute)

	if err != nil {
		return "", err
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("archive must be regular file")
	}

	return persistentRARIndexPath(
		directory, absolute, info,
	) + ".retry", nil
}

func validRARRetryReason(reason string) bool {
	switch reason {
	case RARRetryZIP, RARRetryUnsupported, RARRetryTemporary:
		return true
	}

	return false
}

// RARRetryDeferred checks persistent retry state for
// the current source fingerprint.
func RARRetryDeferred(filename string, now time.Time) bool {
	name, err := rarRetryPath(filename)

	if err != nil {
		return false
	}

	info, err := os.Lstat(name)

	if err != nil ||
		!info.Mode().IsRegular() ||
		info.Size() <= 0 ||
		info.Size() > maxRARRetryBytes {
		return false
	}

	data, err := readRARIndex(name)

	if err != nil || len(data) > maxRARRetryBytes {
		return false
	}

	var record rarRetryRecord

	if err := json.Unmarshal(data, &record); err != nil {
		return false
	}

	if record.Version != rarRetryVersion ||
		!validRARRetryReason(record.Reason) {
		return false
	}

	if record.Reason == RARRetryZIP {
		return record.RetryAfter == 0
	}

	if record.RetryAfter <= now.Unix() ||
		record.RetryAfter > now.Add(25*time.Hour).Unix() {
		return false
	}

	return true
}

// SaveRARRetry stores disposable retry metadata atomically.
// Non-ZIP failures expire so temporary storage or decoder
// failures cannot permanently prevent future indexing.
func SaveRARRetry(
	filename, reason string,
	now time.Time,
) error {
	if !validRARRetryReason(reason) {
		return fmt.Errorf("invalid RAR retry reason")
	}

	name, err := rarRetryPath(filename)

	if err != nil {
		return err
	}

	return saveRARRetryAtPath(name, reason, now)
}

// Save against the fingerprint captured before inspection.
func saveRARRetryAtPath(
	name, reason string,
	now time.Time,
) error {
	if !validRARRetryReason(reason) {
		return fmt.Errorf("invalid RAR retry reason")
	}

	record := rarRetryRecord{
		Version: rarRetryVersion,
		Reason:  reason,
	}

	switch reason {
	case RARRetryUnsupported:
		record.RetryAfter = now.Add(24 * time.Hour).Unix()

	case RARRetryTemporary:
		record.RetryAfter = now.Add(time.Hour).Unix()
	}

	data, err := json.Marshal(record)

	if err != nil {
		return err
	}

	return writeRARIndex(
		filepath.Dir(name), name, data,
	)
}

// ClearRARRetry removes retry metadata for the current
// fingerprint. Original archives are never modified.
func ClearRARRetry(filename string) error {
	name, err := rarRetryPath(filename)

	if err != nil {
		return err
	}

	err = os.Remove(name)

	if os.IsNotExist(err) {
		return nil
	}

	return err
}
