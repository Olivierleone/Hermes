//go:build !linux

package archive

import "os"

// Other platforms retain the portable path, size and
// modification-time fingerprint.
func persistentRARIdentity(info os.FileInfo) string {
	return ""
}

// Windows directory permissions are managed through ACLs.
func privateRARIndexDirectory(info os.FileInfo) bool {
	return info.IsDir()
}
