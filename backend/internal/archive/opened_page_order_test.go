package archive

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyOpenedPageOrder(t *testing.T) {
	for _, scenario := range []struct {
		name    string
		entries []string
		matches bool
	}{
		{
			"Matching",
			[]string{"001.jpg", "002.jpg"},
			true,
		},
		{
			"Different",
			[]string{"002.jpg", "001.jpg"},
			false,
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			directory := t.TempDir()

			t.Setenv("HERMES_ALLOWED_ROOTS", directory)

			filename := filepath.Join(directory, "comic.cbz")

			file, err := os.Create(filename)
			if err != nil {
				t.Fatal(err)
			}

			writer := zip.NewWriter(file)

			for _, name := range scenario.entries {
				entry, err := writer.Create(name)
				if err != nil {
					t.Fatal(err)
				}

				if _, err := entry.Write([]byte("page")); err != nil {
					t.Fatal(err)
				}
			}

			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}

			if err := file.Close(); err != nil {
				t.Fatal(err)
			}

			info, err := os.Stat(filename)
			if err != nil {
				t.Fatal(err)
			}

			book, err := OpenAuthorized(
				AuthorizedSource{
					Path:      filename,
					RootPath:  directory,
					LibraryID: "test",
				},
				info.Size(),
				info.ModTime().UnixNano(),
			)

			if err != nil {
				t.Fatal(err)
			}
			defer book.Close()

			evidence, err := VerifyOpenedPageOrder(
				context.Background(), book,
			)

			if err != nil {
				t.Fatal(err)
			}

			if evidence.Matches != scenario.matches {
				t.Fatalf("Unexpected evidence: %+v", evidence)
			}

			ctx, cancel := context.WithCancel(
				context.Background(),
			)
			cancel()

			if _, err := VerifyOpenedPageOrder(
				ctx, book,
			); err == nil {
				t.Fatal("Cancelled verification accepted")
			}

			t.Logf("Page-order evidence: %+v", evidence)
		})
	}
}
