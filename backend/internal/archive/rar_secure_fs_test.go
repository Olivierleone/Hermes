package archive

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

var errRestrictedRARTest = errors.New(
	"restricted filesystem rejected access",
)

type rejectedRARFilesystem struct {
	opens int
}

func (f *rejectedRARFilesystem) Open(
	name string,
) (fs.File, error) {
	f.opens++
	return nil, errRestrictedRARTest
}

func TestRARRestrictedFilesystemFallback(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "test.cbr")

	if err := os.WriteFile(
		filename,
		[]byte("test archive"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	for _, enabled := range []bool{false, true} {
		directory := ""

		if enabled {
			directory = t.TempDir()
		}

		t.Setenv("HERMES_RAR_INDEX_DIR", directory)

		filesystem := &rejectedRARFilesystem{}

		_, err := listCBRFilesWithFilesystem(
			filename,
			nil,
			filesystem,
		)

		if !errors.Is(err, errRestrictedRARTest) {
			t.Fatalf(
				"Filesystem restriction not preserved: %v",
				err,
			)
		}

		if filesystem.opens < 1 {
			t.Fatal("Restricted filesystem was bypassed")
		}
	}

	t.Log("Restricted filesystem enforced with indexing disabled.")
	t.Log("Restricted filesystem enforced with indexing enabled.")
	t.Log("Fallback does not bypass filesystem restrictions.")
}
