package metadata

import "testing"

// prepareGroupingTestBook creates a temporary archive
// and prepares its proposed metadata and series membership.
func prepareGroupingTestBook(
	t *testing.T,
	libraryID string,
	relativePath string,
) PreparedMetadata {
	t.Helper()

	book := createExtractionBook(t, relativePath, nil)

	result, err := PrepareBookMetadata(libraryID, book)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

// TestGroupingSameSeries verifies issues from the same
// comic run receive the same series identity.
func TestGroupingSameSeries(t *testing.T) {
	first := prepareGroupingTestBook(
		t, "comics",
		"Batman (2016)/Batman 001 (2016).cbz",
	)

	second := prepareGroupingTestBook(
		t, "comics",
		"Batman (2016)/Batman 025 (2018).cbz",
	)

	if first.Series == nil || second.Series == nil {
		t.Fatal("series assignment missing")
	}

	if first.Series.ID != second.Series.ID {
		t.Fatal("issues from the same run were separated")
	}
}

// TestGroupingDifferentRuns verifies independently
// published comic runs receive different identities.
func TestGroupingDifferentRuns(t *testing.T) {
	first := prepareGroupingTestBook(
		t, "comics",
		"Batman (2011)/Batman 001.cbz",
	)

	second := prepareGroupingTestBook(
		t, "comics",
		"Batman (2016)/Batman 001.cbz",
	)

	if first.Series == nil || second.Series == nil {
		t.Fatal("series assignment missing")
	}

	if first.Series.ID == second.Series.ID {
		t.Fatal("different comic runs were merged")
	}
}

// TestGroupingTransformers verifies distinct publisher
// directories and series runs remain independent.
func TestGroupingTransformers(t *testing.T) {
	first := prepareGroupingTestBook(
		t, "comics",
		"IDW/The Transformers v3 (2019-2022)/The Transformers 027 (2021).cbz",
	)

	second := prepareGroupingTestBook(
		t, "comics",
		"Image/The Transformers v5 (2023-2025)/The Transformers 028 (2026).cbz",
	)

	if first.Series == nil || second.Series == nil {
		t.Fatal("series assignment missing")
	}

	if first.Series.ID == second.Series.ID {
		t.Fatal("Transformers runs were merged")
	}

	if first.Series.StartYear == nil ||
		*first.Series.StartYear != 2019 {
		t.Fatal("incorrect first run year")
	}

	if second.Series.StartYear == nil ||
		*second.Series.StartYear != 2023 {
		t.Fatal("incorrect second run year")
	}

	if second.Metadata.Year == nil ||
		*second.Metadata.Year != 2026 {
		t.Fatal("publication year was overwritten")
	}
}

// TestGroupingMangaVolumes verifies individual manga
// volumes belong to one shared series.
func TestGroupingMangaVolumes(t *testing.T) {
	first := prepareGroupingTestBook(
		t, "manga",
		"Naruto/Naruto (CM) v30.cbz",
	)

	second := prepareGroupingTestBook(
		t, "manga",
		"Naruto/Naruto (CM) v56.cbz",
	)

	if first.Series == nil || second.Series == nil {
		t.Fatal("manga series assignment missing")
	}

	if first.Series.ID != second.Series.ID {
		t.Fatal("manga volumes were separated")
	}

	if first.Context.NumberKind != "volume" ||
		second.Context.NumberKind != "volume" {
		t.Fatal("volume classification was lost")
	}
}

// TestGroupingMangaSequels verifies similarly named
// manga sequels retain independent series identities.
func TestGroupingMangaSequels(t *testing.T) {
	first := prepareGroupingTestBook(
		t, "manga",
		"Feng Shen Ji Trilogy/Feng Shen Ji II (2011-2012)/Feng Shen Ji II - c057.cbz",
	)

	second := prepareGroupingTestBook(
		t, "manga",
		"Feng Shen Ji Trilogy/Feng Shen Ji III (2012-2014)/Feng Shen Ji III - c057.cbz",
	)

	if first.Series == nil || second.Series == nil {
		t.Fatal("series assignment missing")
	}

	if first.Series.ID == second.Series.ID {
		t.Fatal("distinct manga sequels were merged")
	}
}

// TestGroupingStandalone verifies unknown series remain
// ungrouped without losing descriptive metadata.
func TestGroupingStandalone(t *testing.T) {
	result := prepareGroupingTestBook(
		t, "comics",
		"Oneshots/Transformers Redemption (2015).cbz",
	)

	if result.Series != nil {
		t.Fatal("unsupported series identity was invented")
	}

	if result.Metadata.Title != "Transformers Redemption" {
		t.Fatal("standalone title was lost")
	}
}

// TestGroupingUnrelatedFolder verifies collection dates
// are not automatically assigned as series starting years.
func TestGroupingUnrelatedFolder(t *testing.T) {
	result := prepareGroupingTestBook(
		t, "comics",
		"Collection (1984-2025)/Batman 001.cbz",
	)

	if result.Series == nil {
		t.Fatal("series assignment missing")
	}

	if result.Context.SeriesStartYear != nil ||
		result.Series.StartYear != nil {
		t.Fatal("unrelated collection year was accepted")
	}
}

// TestGroupingEmbeddedConflict verifies conflicting
// filename hints do not override embedded metadata.
func TestGroupingEmbeddedConflict(t *testing.T) {
	xmlData := `
<ComicInfo>
    <Series>Correct Series</Series>
    <Number>12</Number>
</ComicInfo>`

	book := createExtractionBook(
		t,
		"Wrong Series (2016)/Wrong Series v05.cbz",
		&xmlData,
	)

	result, err := PrepareBookMetadata("comics", book)
	if err != nil {
		t.Fatal(err)
	}

	if result.Series == nil ||
		result.Series.Name != "Correct Series" {
		t.Fatal("embedded series identity was lost")
	}

	if result.Context.NumberKind != "" {
		t.Fatal("conflicting numbering hint was retained")
	}

	if result.Context.SeriesStartYear != nil {
		t.Fatal("conflicting folder year was retained")
	}
}

// TestGroupingReleaseAnnotations verifies recognized release
// tags do not prevent manga volumes from being grouped.
func TestGroupingReleaseAnnotations(t *testing.T) {
	first := prepareGroupingTestBook(
		t, "manga",
		"Toriko (2011-2018)/Toriko v07 (2011) (Digital) (aKraa).cbz",
	)

	if first.Series == nil ||
		first.Series.Name != "Toriko" ||
		first.Metadata.Number != "7" {
		t.Fatal("release annotation prevented grouping")
	}
}

// TestGroupingVolumeRange verifies collected volume
// ranges are not interpreted as series run numbers.
func TestGroupingVolumeRange(t *testing.T) {
	first := prepareGroupingTestBook(
		t, "manga",
		"Bleach v01-v74 COMPLETE/Bleach v28 (2009) (Digital) (Empire).cbz",
	)

	second := prepareGroupingTestBook(
		t, "manga",
		"Bleach v01-v74 COMPLETE/Bleach v74 (2018) (Digital) (aKraa).cbz",
	)

	if first.Series == nil || second.Series == nil {
		t.Fatal("Bleach grouping missing")
	}

	if first.Series.ID != second.Series.ID {
		t.Fatal("Bleach volumes were separated")
	}

	if first.Series.RunVolume != nil ||
		second.Series.RunVolume != nil {
		t.Fatal("volume range mistaken for series run")
	}
}

// TestGroupingNumberedFolder verifies organizational
// directory prefixes do not prevent run detection.
func TestGroupingNumberedFolder(t *testing.T) {
	result := prepareGroupingTestBook(
		t, "comics",
		"IDW/03. The Transformers v3 01-42 (2019-2022)(digital)/The Transformers 027 (2021).cbz",
	)

	if result.Series == nil {
		t.Fatal("series assignment missing")
	}

	if result.Series.StartYear == nil ||
		*result.Series.StartYear != 2019 {
		t.Fatal("series starting year was lost")
	}

	if result.Series.RunVolume == nil ||
		*result.Series.RunVolume != 3 {
		t.Fatal("series run number was lost")
	}
}

// TestGroupingNestedOrderPrefix verifies multi-level
// organizational numbering does not prevent folder matching.
func TestGroupingNestedOrderPrefix(t *testing.T) {
	result := prepareGroupingTestBook(
		t, "comics",
		"IDW/02.01 The Transformers - More Than Meets the Eye (001-055)(2012-)(digital)/The Transformers - More Than Meets the Eye 023 (2013).cbz",
	)

	if result.Series == nil ||
		result.Series.StartYear == nil ||
		*result.Series.StartYear != 2012 {
		t.Fatal("numbered folder context was not detected")
	}
}
