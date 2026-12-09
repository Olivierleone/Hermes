package metadata

import (
	"errors"
	"strings"
	"testing"

	"hermes/internal/archive"
	"hermes/internal/database"
)

// TestParseComicInfo verifies extraction of descriptive
// metadata from a representative ComicInfo.xml document.
func TestParseComicInfo(t *testing.T) {
	data := []byte(`
<ComicInfo>
    <Title> Learning to Crawl </Title>
    <Series>The Amazing Spider-Man</Series>
    <Number>1.1</Number>
    <Volume>2014</Volume>
    <Year>2014</Year>
    <Month>5</Month>
    <Day>7</Day>
    <Publisher>Marvel</Publisher>
    <Imprint>Marvel Comics</Imprint>
    <Writer>Dan Slott</Writer>
    <Penciller>Ramon Perez</Penciller>
    <Inker>Test Inker</Inker>
    <Colorist>Test Colorist</Colorist>
    <Letterer>Test Letterer</Letterer>
    <CoverArtist>Test Artist</CoverArtist>
    <Editor>Test Editor</Editor>
    <Genre>Superhero, Action</Genre>
    <Summary>Test &amp; summary</Summary>
    <Characters>Spider-Man, Peter Parker</Characters>
    <Teams>Avengers</Teams>
    <StoryArc>Learning to Crawl</StoryArc>
    <LanguageISO>en</LanguageISO>
    <Manga>No</Manga>
    <AgeRating>Teen</AgeRating>
</ComicInfo>
`)

	result, err := ParseComicInfo(data)
	if err != nil {
		t.Fatal(err)
	}

	fields := map[string][2]string{
		"Title":       {result.Title, "Learning to Crawl"},
		"Series":      {result.Series, "The Amazing Spider-Man"},
		"Number":      {result.Number, "1.1"},
		"Publisher":   {result.Publisher, "Marvel"},
		"Imprint":     {result.Imprint, "Marvel Comics"},
		"Writer":      {result.Writer, "Dan Slott"},
		"Penciller":   {result.Penciller, "Ramon Perez"},
		"Inker":       {result.Inker, "Test Inker"},
		"Colorist":    {result.Colorist, "Test Colorist"},
		"Letterer":    {result.Letterer, "Test Letterer"},
		"CoverArtist": {result.CoverArtist, "Test Artist"},
		"Editor":      {result.Editor, "Test Editor"},
		"Genre":       {result.Genre, "Superhero, Action"},
		"Summary":     {result.Summary, "Test & summary"},
		"Characters":  {result.Characters, "Spider-Man, Peter Parker"},
		"Teams":       {result.Teams, "Avengers"},
		"StoryArc":    {result.StoryArc, "Learning to Crawl"},
		"Language":    {result.Language, "en"},
		"Manga":       {result.Manga, "No"},
		"AgeRating":   {result.AgeRating, "Teen"},
	}

	for name, values := range fields {
		if values[0] != values[1] {
			t.Errorf(
				"%s: expected %q, got %q",
				name, values[1], values[0],
			)
		}
	}

	if result.Volume == nil || *result.Volume != 2014 {
		t.Fatal("incorrect volume")
	}

	if result.Year == nil || *result.Year != 2014 {
		t.Fatal("incorrect publication year")
	}

	if result.Month == nil || *result.Month != 5 {
		t.Fatal("incorrect publication month")
	}

	if result.Day == nil || *result.Day != 7 {
		t.Fatal("incorrect publication day")
	}

	if result.Source != database.MetadataSourceComicInfo {
		t.Fatal("incorrect metadata provenance")
	}
}

// TestParseComicInfoMissingFields verifies that absent
// metadata is not replaced with invented values.
func TestParseComicInfoMissingFields(t *testing.T) {
	result, err := ParseComicInfo([]byte(`
<ComicInfo>
    <Series>One Piece</Series>
</ComicInfo>
`))

	if err != nil {
		t.Fatal(err)
	}

	if result.Series != "One Piece" {
		t.Fatal("series was not preserved")
	}

	if result.Title != "" ||
		result.Publisher != "" ||
		result.Writer != "" {
		t.Fatal("missing metadata was unexpectedly populated")
	}

	if result.Year != nil ||
		result.Month != nil ||
		result.Day != nil ||
		result.Volume != nil {
		t.Fatal("unknown numeric fields must remain nil")
	}
}

// TestParseComicInfoInvalidNumbers verifies malformed
// numeric fields do not invalidate other useful metadata.
func TestParseComicInfoInvalidNumbers(t *testing.T) {
	result, err := ParseComicInfo([]byte(`
<ComicInfo>
    <Series>Batman</Series>
    <Number>Annual 1</Number>
    <Volume>unknown</Volume>
    <Year>-1</Year>
    <Month>15</Month>
    <Day>32</Day>
</ComicInfo>
`))

	if err != nil {
		t.Fatal(err)
	}

	if result.Series != "Batman" ||
		result.Number != "Annual 1" {
		t.Fatal("valid descriptive metadata was lost")
	}

	if result.Volume != nil ||
		result.Year != nil ||
		result.Month != nil ||
		result.Day != nil {
		t.Fatal("invalid numeric fields were accepted")
	}
}

// TestParseComicInfoManga verifies manga-specific metadata
// and reading direction are preserved.
func TestParseComicInfoManga(t *testing.T) {
	result, err := ParseComicInfo([]byte(`
<ComicInfo>
    <Series>Berserk</Series>
    <Number>12</Number>
    <Publisher>Hakusensha</Publisher>
    <Manga>YesAndRightToLeft</Manga>
    <LanguageISO>ja</LanguageISO>
</ComicInfo>
`))

	if err != nil {
		t.Fatal(err)
	}

	if result.Series != "Berserk" ||
		result.Number != "12" ||
		result.Manga != "YesAndRightToLeft" ||
		result.Language != "ja" {
		t.Fatal("manga metadata was not preserved")
	}
}

// TestParseComicInfoIssueNumbers verifies non-integer
// issue identifiers remain unchanged.
func TestParseComicInfoIssueNumbers(t *testing.T) {
	for _, number := range []string{
		"0", "0.5", "1A", "1.1", "Annual 1", "-1",
	} {
		t.Run(number, func(t *testing.T) {
			data := []byte(
				"<ComicInfo><Number>" +
					number +
					"</Number></ComicInfo>",
			)

			result, err := ParseComicInfo(data)
			if err != nil {
				t.Fatal(err)
			}

			if result.Number != number {
				t.Fatal("issue identifier changed")
			}
		})
	}
}

// TestParseComicInfoMalformed verifies invalid XML
// and unexpected document roots are rejected.
func TestParseComicInfoMalformed(t *testing.T) {
	for _, data := range []string{
		"",
		"<ComicInfo>",
		"<ComicInfo><Title>Test</ComicInfo>",
		"<Unknown><Title>Test</Title></Unknown>",
	} {
		if _, err := ParseComicInfo([]byte(data)); err == nil {
			t.Fatalf("invalid XML accepted: %q", data)
		}
	}
}

// TestParseComicInfoOversized verifies the parser also
// enforces the archive metadata size limit.
func TestParseComicInfoOversized(t *testing.T) {
	data := []byte(
		strings.Repeat("x", archive.MaxComicInfoSize+1),
	)

	_, err := ParseComicInfo(data)

	if !errors.Is(err, archive.ErrComicInfoTooLarge) {
		t.Fatalf("expected size limit rejection, got %v", err)
	}
}
