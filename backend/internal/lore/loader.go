package lore

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"hermes/internal/database"
	"hermes/internal/readinglist"
)

// MaxPackBytes bounds the size of a single local lore pack.
const MaxPackBytes = 16 * 1024 * 1024

// MaxPackFiles bounds the number of supported files discovered
// during a single directory traversal.
const MaxPackFiles = 10000

// Pack describes a discovered local lore document.
type Pack struct {
	Path       string
	Kind       string
	UniverseID string
}

// ImportResult describes one completed or skipped pack import.
type ImportResult struct {
	Path        string
	Fingerprint string
	Kind        string
	Skipped     bool
	Imported    int
}

// Discover finds supported regular files inside a configured
// lore directory without following symbolic links.
//
// The first directory component may identify a CBL universe.
func Discover(root string) ([]Pack, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	info, err := os.Lstat(absolute)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() ||
		info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("invalid lore root")
	}

	packs := make([]Pack, 0)

	err = filepath.WalkDir(
		absolute,
		func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.Type()&os.ModeSymlink != 0 {
				return nil
			}

			if entry.IsDir() {
				return nil
			}

			if !entry.Type().IsRegular() {
				return nil
			}

			extension := strings.ToLower(
				filepath.Ext(entry.Name()),
			)

			var kind string

			switch extension {
			case ".cbl":
				kind = "cbl"
			case ".json":
				kind = "chronology"
			default:
				return nil
			}

			if len(packs) >= MaxPackFiles {
				return fmt.Errorf("lore file limit exceeded")
			}

			relative, err := filepath.Rel(absolute, path)
			if err != nil {
				return err
			}

			components := strings.Split(
				filepath.ToSlash(relative), "/",
			)

			universeID := ""

			if len(components) > 1 {
				switch components[0] {
				case "marvel", "dc", "star-wars",
					"transformers", "tmnt", "hellboy",
					"gi-joe", "power-rangers", "alien",
					"predator", "sonic", "godzilla",
					"doctor-who", "star-trek", "spawn",
					"invincible", "walking-dead":

					universeID = components[0]
				}
			}

			packs = append(packs, Pack{
				Path:       path,
				Kind:       kind,
				UniverseID: universeID,
			})

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return packs, nil
}

// readPack reads a bounded regular file and rejects direct
// symbolic links and files replaced during opening.
//
// Lore directories must be controlled by a trusted administrator.
func readPack(path string) ([]byte, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}

	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("invalid lore file type")
	}

	if before.Size() > MaxPackBytes {
		return nil, fmt.Errorf("lore pack too large")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if !opened.Mode().IsRegular() ||
		!os.SameFile(before, opened) {
		return nil, fmt.Errorf("lore file changed during opening")
	}

	data, err := io.ReadAll(
		io.LimitReader(file, MaxPackBytes+1),
	)

	if err != nil {
		return nil, err
	}

	if len(data) > MaxPackBytes {
		return nil, fmt.Errorf("lore pack too large")
	}

	return data, nil
}

// parseChronology decodes one strictly validated chronology
// JSON object without accepting trailing JSON documents.
func parseChronology(
	data []byte,
) (database.ChronologyImportInput, error) {
	var input *database.ChronologyImportInput

	data = bytes.TrimPrefix(
		data, []byte{0xef, 0xbb, 0xbf},
	)

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		return database.ChronologyImportInput{}, err
	}

	if input == nil {
		return database.ChronologyImportInput{},
			fmt.Errorf("empty chronology pack")
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return database.ChronologyImportInput{},
			fmt.Errorf("unexpected chronology content")
	}

	return *input, nil
}

// parseCBLPack converts a static CBL document into the
// existing persistent timeline import format.
func parseCBLPack(
	data []byte,
	universeID string,
) (database.CBLImportInput, error) {
	list, err := readinglist.ParseCBL(
		bytes.NewReader(data),
	)

	if err != nil {
		return database.CBLImportInput{}, err
	}

	result := database.CBLImportInput{
		Name:        list.Name,
		Description: list.Description,
		UniverseID:  universeID,
		Entries: make(
			[]database.CBLImportEntry,
			0, len(list.Entries),
		),
	}

	for _, entry := range list.Entries {
		external, err := json.Marshal(entry.Databases)

		if err != nil {
			return database.CBLImportInput{}, err
		}

		result.Entries = append(
			result.Entries,
			database.CBLImportEntry{
				Comic:              entry.Comic,
				ExternalReferences: external,
				RawVolume:          entry.RawVolume,
				RawYear:            entry.RawYear,
			},
		)
	}

	return result, nil
}

// EnsureStorage initializes persistent lore-pack fingerprints.
func EnsureStorage(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS lore_pack_imports (
    fingerprint TEXT PRIMARY KEY,
    kind TEXT NOT NULL
        CHECK(kind IN ('cbl', 'chronology')),
    imported_at INTEGER NOT NULL DEFAULT (unixepoch())
);
`)

	return err
}

// Import loads a supported local pack, skipping previously
// imported content with the same interpretation.
//
// Imports use the existing transactional database engines.
// No comic archives are opened or modified.
func Import(
	db *sql.DB,
	pack Pack,
) (ImportResult, error) {
	result := ImportResult{
		Path: pack.Path,
		Kind: pack.Kind,
	}

	if pack.Kind != "cbl" &&
		pack.Kind != "chronology" {
		return result, fmt.Errorf("unsupported lore pack")
	}

	data, err := readPack(pack.Path)

	if err != nil {
		return result, err
	}

	hash := sha256.New()

	hash.Write([]byte(
		pack.Kind + "\x00" + pack.UniverseID + "\x00",
	))

	hash.Write(data)

	result.Fingerprint = hex.EncodeToString(hash.Sum(nil))

	var exists bool

	err = db.QueryRow(`
SELECT EXISTS (
    SELECT 1 FROM lore_pack_imports
    WHERE fingerprint = ?
)
`, result.Fingerprint).Scan(&exists)

	if err != nil {
		return result, err
	}

	if exists {
		result.Skipped = true
		return result, nil
	}

	switch pack.Kind {
	case "cbl":
		input, err := parseCBLPack(
			data, pack.UniverseID,
		)

		if err != nil {
			return result, err
		}

		imported, err := database.ImportCBLReadingList(
			db, input,
		)

		if err != nil {
			return result, err
		}

		result.Imported = imported.Imported
		result.Skipped = imported.AlreadyImported

	case "chronology":
		input, err := parseChronology(data)

		if err != nil {
			return result, err
		}

		imported, err := database.ImportChronology(
			db, input,
		)

		if err != nil {
			return result, err
		}

		result.Imported = imported.Imported
	}

	_, err = db.Exec(`
INSERT OR IGNORE INTO lore_pack_imports (
    fingerprint, kind
)
VALUES (?, ?)
`, result.Fingerprint, pack.Kind)

	return result, err
}
