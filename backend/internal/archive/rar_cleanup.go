package archive

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const RARCleanupGracePeriod = 7 * 24 * time.Hour

var rarCacheFilename = regexp.MustCompile(
	`^[a-f0-9]{64}\.ridx(\.retry)?$`,
)

type RARCleanupCandidate struct {
	Name     string
	Size     int64
	Modified time.Time
}

type RARCleanupReport struct {
	Archives           int
	ActiveIndexes      int
	ActiveRetries      int
	RecentUnreferenced int
	IgnoredFiles       int
	Candidates         []RARCleanupCandidate
	ReclaimableBytes   int64
}

// AuditRARCache identifies unreferenced cache files.
// It never deletes or modifies cache entries or archives.
func AuditRARCache(
	roots []string,
	now time.Time,
) (RARCleanupReport, error) {
	var report RARCleanupReport

	directory := os.Getenv("HERMES_RAR_INDEX_DIR")

	if directory == "" {
		return report, fmt.Errorf(
			"persistent RAR storage disabled",
		)
	}

	info, err := os.Lstat(directory)

	if err != nil ||
		!info.IsDir() ||
		info.Mode()&os.ModeSymlink != 0 ||
		!privateRARIndexDirectory(info) {
		return report, fmt.Errorf(
			"invalid persistent RAR directory",
		)
	}

	if len(roots) == 0 {
		return report, fmt.Errorf(
			"complete archive roots required",
		)
	}

	active := make(map[string]bool)

	for _, root := range roots {
		absolute, err := filepath.Abs(root)

		if err != nil {
			return report, err
		}

		rootInfo, err := os.Lstat(absolute)

		if err != nil ||
			!rootInfo.IsDir() ||
			rootInfo.Mode()&os.ModeSymlink != 0 {
			return report, fmt.Errorf(
				"invalid library root: %s", root,
			)
		}

		err = filepath.WalkDir(
			absolute,
			func(
				filename string,
				entry fs.DirEntry,
				walkErr error,
			) error {
				if walkErr != nil {
					return walkErr
				}

				if entry.Type()&os.ModeSymlink != 0 {
					return fmt.Errorf(
						"symlink requires manual review: %s",
						filename,
					)
				}

				if entry.IsDir() ||
					!entry.Type().IsRegular() {
					return nil
				}

				switch strings.ToLower(filepath.Ext(filename)) {
				case ".cbr", ".cbz":
				default:
					return nil
				}

				source, err := entry.Info()

				if err != nil {
					return err
				}

				key := filepath.Base(
					persistentRARIndexPath(
						directory, filename, source,
					),
				)

				if !active[key] {
					report.Archives++
				}

				active[key] = true
				active[key+".retry"] = true

				return nil
			},
		)

		if err != nil {
			return report, fmt.Errorf(
				"incomplete library discovery: %w", err,
			)
		}
	}

	if report.Archives == 0 {
		return report, fmt.Errorf(
			"empty library inventory; cleanup audit aborted",
		)
	}

	entries, err := os.ReadDir(directory)

	if err != nil {
		return report, err
	}

	for _, entry := range entries {
		name := entry.Name()

		if !rarCacheFilename.MatchString(name) ||
			!entry.Type().IsRegular() {
			report.IgnoredFiles++
			continue
		}

		info, err := entry.Info()

		if err != nil {
			return report, err
		}

		if !info.Mode().IsRegular() {
			report.IgnoredFiles++
			continue
		}

		if active[name] {
			if strings.HasSuffix(name, ".retry") {
				report.ActiveRetries++
			} else {
				report.ActiveIndexes++
			}

			continue
		}

		if now.Sub(info.ModTime()) < RARCleanupGracePeriod {
			report.RecentUnreferenced++
			continue
		}

		report.Candidates = append(
			report.Candidates,
			RARCleanupCandidate{
				Name:     name,
				Size:     info.Size(),
				Modified: info.ModTime(),
			},
		)

		report.ReclaimableBytes += info.Size()
	}

	return report, nil
}
