package metadata

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestClassifyShowcaseFilename(t *testing.T) {
	cases := []struct {
		name     string
		expected string
	}{
		{"front_cover.jpg", "front"},
		{"001-front-cover.png", "front"},
		{"FrontCover.JPG", "front"},
		{"backcover.jpg", "back"},
		{"999_back_cover.webp", "back"},
		{"book_spine.png", "spine"},
		{"SPINE.jpg", "spine"},
		{"dust_jacket.jpg", "wraparound"},
		{"wraparound_cover.jpg", "wraparound"},
		{"full-cover.png", "wraparound"},
		{"cover.jpg", "unspecified"},
		{"000_cover.png", "unspecified"},
		{"folder/front_cover.jpg", "front"},
		{`folder\back_cover.jpg`, "back"},
		{"099.jpg", ""},
		{"double_page.jpg", ""},
		{"spine_injury.jpg", ""},
		{"inside_back_cover.jpg", ""},
		{"front_cover_variant.jpg", ""},
		{"chapter_1_cover.jpg", ""},
		{"advertisement.jpg", ""},
		{"backstory.png", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyShowcaseFilename(tc.name)

			if got != tc.expected {
				t.Fatalf("expected %q, got %q", tc.expected, got)
			}
		})
	}
}

type showcaseFilenameFixture struct {
	names []string
}

func (b showcaseFilenameFixture) PageCount() int {
	return len(b.names)
}

func (b showcaseFilenameFixture) PageName(index int) (string, error) {
	return b.names[index], nil
}

func (b showcaseFilenameFixture) OpenPage(index int) (io.ReadCloser, error) {
	panic("filename detection must not decompress images")
}

func (b showcaseFilenameFixture) Close() error {
	return nil
}

func TestDetectShowcaseFilenameCandidates(t *testing.T) {
	t.Run("one based page indexes", func(t *testing.T) {
		book := showcaseFilenameFixture{
			names: []string{
				"001.jpg",
				"front_cover.jpg",
				"002.jpg",
				"spine.jpg",
				"back_cover.jpg",
			},
		}

		candidates, err := DetectShowcaseFilenameCandidates(
			context.Background(), book,
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(candidates) != 3 {
			t.Fatalf("unexpected candidate count: %d", len(candidates))
		}

		expected := []int{2, 4, 5}

		for index, candidate := range candidates {
			if candidate.SourcePage != expected[index] {
				t.Fatal("incorrect page index")
			}

			if !candidate.ReviewRequired {
				t.Fatal("unverified filename accepted automatically")
			}
		}
	})

	t.Run("duplicate surfaces require review", func(t *testing.T) {
		book := showcaseFilenameFixture{
			names: []string{
				"edition1/front_cover.jpg",
				"edition2/front_cover.jpg",
			},
		}

		candidates, err := DetectShowcaseFilenameCandidates(
			context.Background(), book,
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(candidates) != 2 {
			t.Fatal("duplicate candidates lost")
		}

		for _, candidate := range candidates {
			if candidate.Evidence != "ambiguous_filename" ||
				!candidate.ReviewRequired {
				t.Fatal("ambiguous candidate was not flagged")
			}
		}
	})

	t.Run("ordinary pages produce no candidates", func(t *testing.T) {
		book := showcaseFilenameFixture{
			names: []string{"001.jpg", "002.jpg", "003.jpg"},
		}

		candidates, err := DetectShowcaseFilenameCandidates(
			context.Background(), book,
		)

		if err != nil || len(candidates) != 0 || candidates == nil {
			t.Fatal("unexpected ordinary page candidates")
		}
	})

	t.Run("bounded candidate count", func(t *testing.T) {
		book := showcaseFilenameFixture{}

		for i := 0; i < 1000; i++ {
			book.names = append(
				book.names,
				fmt.Sprintf("%d_front_cover.jpg", i),
			)
		}

		candidates, err := DetectShowcaseFilenameCandidates(
			context.Background(), book,
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(candidates) != MaxShowcaseCandidates {
			t.Fatal("candidate limit not enforced")
		}
	})

	t.Run("cancelled request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		book := showcaseFilenameFixture{
			names: []string{"front_cover.jpg"},
		}

		_, err := DetectShowcaseFilenameCandidates(ctx, book)

		if !errors.Is(err, context.Canceled) {
			t.Fatal("cancelled request was not respected")
		}
	})
}
