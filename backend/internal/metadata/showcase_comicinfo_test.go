package metadata

import (
	"context"
	"errors"
	"testing"

	"hermes/internal/archive"
)

func TestShowcaseComicInfoCandidates(t *testing.T) {
	book := showcaseFilenameFixture{
		names: []string{
			"001.jpg",
			"002.jpg",
			"003.jpg",
			"004.jpg",
		},
	}

	order := archive.PageOrderEvidence{
		Matches:   true,
		PageCount: 4,
	}

	cases := []struct {
		name     string
		pages    string
		expected int
		evidence string
	}{
		{
			"explicit front and back",
			`<Page Image="0" Type="FrontCover"/><Page Image="3" Type="BackCover"/>`,
			2, "comicinfo",
		},
		{
			"interior pages ignored",
			`<Page Image="1" Type="Story"/><Page Image="2" Type="InnerCover"/>`,
			0, "",
		},
		{
			"invalid indexes ignored",
			`<Page Image="-1" Type="FrontCover"/><Page Image="99" Type="BackCover"/><Page Image="abc" Type="FrontCover"/><Page Type="BackCover"/>`,
			0, "",
		},
		{
			"multiple issue covers",
			`<Page Image="0" Type="FrontCover"/><Page Image="2" Type="FrontCover"/>`,
			2, "ambiguous_comicinfo",
		},
		{
			"duplicate annotations",
			`<Page Image="0" Type="FrontCover"/><Page Image="0" Type="FrontCover"/>`,
			1, "ambiguous_comicinfo",
		},
		{
			"conflicting annotations",
			`<Page Image="0" Type="FrontCover"/><Page Image="0" Type="BackCover"/>`,
			2, "ambiguous_comicinfo",
		},
		{
			"case insensitive types",
			`<Page Image="0" Type=" frontcover "/>`,
			1, "comicinfo",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(
				"<ComicInfo><Pages>" +
					tc.pages +
					"</Pages></ComicInfo>",
			)

			got, err := DetectShowcaseComicInfoCandidates(
				context.Background(), data, book, order,
			)

			if err != nil {
				t.Fatal(err)
			}

			if len(got) != tc.expected {
				t.Fatalf("expected %d candidates, got %d", tc.expected, len(got))
			}

			for _, candidate := range got {
				if candidate.Evidence != tc.evidence ||
					!candidate.ReviewRequired ||
					candidate.SourcePage < 1 ||
					candidate.SourcePage > 4 {
					t.Fatalf("unexpected candidate: %+v", candidate)
				}
			}

			if tc.name == "explicit front and back" {
				if got[0].SourcePage != 1 ||
					got[0].Surface != "front" ||
					got[1].SourcePage != 4 ||
					got[1].Surface != "back" {
					t.Fatal("incorrect XML page conversion")
				}
			}
		})
	}

	data := []byte(`<ComicInfo><Pages><Page Image="0" Type="FrontCover"/></Pages></ComicInfo>`)

	t.Run("unverified page order", func(t *testing.T) {
		got, err := DetectShowcaseComicInfoCandidates(
			context.Background(), data, book,
			archive.PageOrderEvidence{PageCount: 4},
		)

		if err != nil || len(got) != 0 {
			t.Fatal("unverified ordering accepted")
		}
	})

	t.Run("mismatched page count", func(t *testing.T) {
		got, err := DetectShowcaseComicInfoCandidates(
			context.Background(), data, book,
			archive.PageOrderEvidence{Matches: true, PageCount: 3},
		)

		if err != nil || len(got) != 0 {
			t.Fatal("mismatched page count accepted")
		}
	})

	t.Run("malformed XML", func(t *testing.T) {
		_, err := DetectShowcaseComicInfoCandidates(
			context.Background(), []byte("<ComicInfo>"), book, order,
		)

		if err == nil {
			t.Fatal("malformed XML accepted")
		}
	})

	t.Run("oversized XML", func(t *testing.T) {
		_, err := DetectShowcaseComicInfoCandidates(
			context.Background(),
			make([]byte, archive.MaxComicInfoSize+1),
			book, order,
		)

		if !errors.Is(err, archive.ErrComicInfoTooLarge) {
			t.Fatal("XML size limit not enforced")
		}
	})

	t.Run("cancelled request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := DetectShowcaseComicInfoCandidates(
			ctx, data, book, order,
		)

		if !errors.Is(err, context.Canceled) {
			t.Fatal("cancellation not respected")
		}
	})
}

func TestMergeShowcaseCandidates(t *testing.T) {
	front := ShowcaseCandidate{
		Surface:        "front",
		SourcePage:     1,
		Evidence:       "comicinfo",
		ReviewRequired: true,
	}

	filename := front
	filename.Evidence = "filename"

	t.Run("corroborated evidence", func(t *testing.T) {
		got := MergeShowcaseCandidates(
			[]ShowcaseCandidate{front},
			[]ShowcaseCandidate{filename},
		)

		if len(got) != 1 ||
			got[0].Evidence != "corroborated" ||
			!got[0].ReviewRequired {
			t.Fatal("corroboration failed")
		}
	})

	t.Run("multiple front covers", func(t *testing.T) {
		other := filename
		other.SourcePage = 2

		got := MergeShowcaseCandidates(
			[]ShowcaseCandidate{front, other},
		)

		if len(got) != 2 {
			t.Fatal("candidate lost")
		}

		for _, candidate := range got {
			if candidate.Evidence != "multiple_candidates" {
				t.Fatal("ambiguity not detected")
			}
		}
	})

	t.Run("conflicting surfaces", func(t *testing.T) {
		other := filename
		other.Surface = "back"

		got := MergeShowcaseCandidates(
			[]ShowcaseCandidate{front, other},
		)

		if len(got) != 2 {
			t.Fatal("conflicting candidate lost")
		}

		for _, candidate := range got {
			if candidate.Evidence != "conflicting_surface" {
				t.Fatal("surface conflict not detected")
			}
		}
	})

	t.Run("invalid candidates ignored", func(t *testing.T) {
		got := MergeShowcaseCandidates(
			[]ShowcaseCandidate{
				{Surface: "front", SourcePage: 0},
				{Surface: "unknown", SourcePage: 1},
			},
		)

		if len(got) != 0 {
			t.Fatal("invalid candidates accepted")
		}
	})

	t.Run("combined candidate limit", func(t *testing.T) {
		candidates := make([]ShowcaseCandidate, 0)

		for i := 1; i <= 1000; i++ {
			candidates = append(candidates, ShowcaseCandidate{
				Surface:    "front",
				SourcePage: i,
				Evidence:   "filename",
			})
		}

		got := MergeShowcaseCandidates(candidates)

		if len(got) != MaxShowcaseCandidates {
			t.Fatal("combined candidate limit not enforced")
		}
	})
}
