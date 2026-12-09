package metadata

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// FolderContext contains possible series-run information
// inferred from the directory containing an archive.
//
// Folder-derived values are hints rather than authoritative
// metadata and must be reconciled with the filename.
type FolderContext struct {
	Directory string
	StartYear *int
	EndYear   *int
	RunVolume *int
}

// Compiled patterns recognize explicit folder-based
// publication ranges and series volume markers.
var (
	folderYearRangePattern = regexp.MustCompile(
		`(?i)\(\s*((?:18|19|20|21)[0-9]{2})\s*-\s*((?:18|19|20|21)[0-9]{2}|present)?\s*\)`,
	)

	folderSingleYearPattern = regexp.MustCompile(
		`\(\s*((?:18|19|20|21)[0-9]{2})\s*\)`,
	)

	// Volume ranges describe collected books rather than
	// independent series runs.
	folderVolumeRangePattern = regexp.MustCompile(
		`(?i)\bv(?:ol(?:ume)?\.?)?\s*[0-9]+\s*-\s*v?(?:ol(?:ume)?\.?)?\s*[0-9]+`,
	)

	folderRunVolumePattern = regexp.MustCompile(
		`(?i)(?:^|[\s_-])v(?:ol(?:ume)?\.?)?\s*([0-9]+)(?:$|[\s_(])`,
	)
)

// ParseFolderContext extracts potential series-run information
// from the immediate parent directory of an archive.
//
// Ancestor collection dates are deliberately ignored because
// they may describe multiple unrelated series or publishers.
func ParseFolderContext(relativePath string) FolderContext {
	normalized := strings.ReplaceAll(relativePath, "\\", "/")
	directory := path.Dir(normalized)

	var result FolderContext

	if directory == "." || directory == "/" {
		return result
	}

	name := path.Base(directory)
	result.Directory = name

	// Prefer an explicit publication range over a single year.
	ranges := folderYearRangePattern.FindAllStringSubmatch(name, -1)

	if len(ranges) == 1 {
		match := ranges[0]

		start := parsePublicationYear(match[1])
		end := parsePublicationYear(match[2])

		if start != nil && (end == nil || *end >= *start) {
			result.StartYear = start
			result.EndYear = end
		}
	} else if len(ranges) == 0 {
		years := folderSingleYearPattern.FindAllStringSubmatch(name, -1)

		if len(years) == 1 {
			result.StartYear = parsePublicationYear(years[0][1])
		}
	}

	// Extract a single explicit series volume marker.
	volumeName := folderVolumeRangePattern.ReplaceAllString(name, " ")
	volumes := folderRunVolumePattern.FindAllStringSubmatch(volumeName, -1)

	if len(volumes) == 1 {
		volume, err := strconv.Atoi(volumes[0][1])

		if err == nil && volume > 0 && volume <= 999999 {
			result.RunVolume = &volume
		}
	}

	return result
}

// folderOrderPrefixPattern recognizes directory ordering
// labels such as "03." and "02.01".
var folderOrderPrefixPattern = regexp.MustCompile(
	`^\s*[0-9]+(?:\.[0-9]+)*\.?\s+`,
)

// stripFolderOrderPrefix removes organizational numbering
// without modifying the original directory name or path.
func stripFolderOrderPrefix(folder string) string {
	return strings.TrimSpace(
		folderOrderPrefixPattern.ReplaceAllString(folder, ""),
	)
}
