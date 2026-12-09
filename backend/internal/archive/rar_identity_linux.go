package archive

import (
	"fmt"
	"os"
	"syscall"
)

// Include filesystem identity and change time so replacements
// preserving size and modification time invalidate old indexes.
func persistentRARIdentity(info os.FileInfo) string {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}

	return fmt.Sprintf(
		"%d:%d:%d:%d",
		stat.Dev,
		stat.Ino,
		stat.Ctim.Sec,
		stat.Ctim.Nsec,
	)
}

func privateRARIndexDirectory(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)

	return ok &&
		info.IsDir() &&
		info.Mode().Perm()&0077 == 0 &&
		stat.Uid == uint32(os.Geteuid())
}
