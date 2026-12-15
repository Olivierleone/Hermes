package securefs

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkFilesystemStages(b *testing.B) {
	directory := b.TempDir()
	b.Setenv("HERMES_ALLOWED_ROOTS", directory)

	filename := filepath.Join(directory, "comic.cbz")

	if err := os.WriteFile(
		filename, []byte("benchmark"), 0600,
	); err != nil {
		b.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		b.Fatal(err)
	}

	root, err := OpenApprovedArchiveRoot(directory)
	if err != nil {
		b.Fatal(err)
	}
	defer root.Close()

	stages := []struct {
		name string
		run  func() error
	}{
		{
			"CanonicalDirectory",
			func() error {
				_, err := CanonicalDirectory(directory)
				return err
			},
		},
		{
			"EvalSymlinks",
			func() error {
				_, err := filepath.EvalSymlinks(filename)
				return err
			},
		},
		{
			"ApprovedRootOpen",
			func() error {
				opened, err := OpenApprovedArchiveRoot(directory)
				if err != nil {
					return err
				}
				return opened.Close()
			},
		},
		{
			"ExistingRootStat",
			func() error {
				return root.ValidateIdentity(filename, info)
			},
		},
		{
			"ExistingRootOpen",
			func() error {
				file, err := root.OpenVerified(
					filename,
					info.Size(),
					info.ModTime().UnixNano(),
					info,
				)
				if err != nil {
					return err
				}
				return file.Close()
			},
		},
		{
			"DirectStatBaseline",
			func() error {
				_, err := os.Stat(filename)
				return err
			},
		},
	}

	for _, stage := range stages {
		b.Run(stage.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				if err := stage.run(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
