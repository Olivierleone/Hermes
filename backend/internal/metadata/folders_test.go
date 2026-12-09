package metadata

import "testing"

// TestParseFolderContext verifies series-run hints from
// representative comic and manga directory structures.
func TestParseFolderContext(t *testing.T) {
	tests := []struct {
		name  string
		path  string
		start int
		end   int
		run   int
	}{
		{
			"OriginalTransformers",
			"Marvel/Transformers v1 (001-080)(1984-1991)/Transformers 078.cbr",
			1984, 1991, 1,
		},
		{
			"ModernTransformers",
			"IDW/The Transformers v3 01-42 (2019-2022)(digital)/The Transformers 027.cbz",
			2019, 2022, 3,
		},
		{
			"NewTransformers",
			"Image/The Transformers v5 01-27 (2023-2025)(digital)/The Transformers 028.cbz",
			2023, 2025, 5,
		},
		{
			"FengShenJi",
			"Feng Shen Ji Trilogy/Feng Shen Ji (2010 - 2011)/Feng Shen Ji - c001.cbz",
			2010, 2011, 0,
		},
		{
			"FengShenJiII",
			"Feng Shen Ji Trilogy/Feng Shen Ji II (2011 - 2012)/Feng Shen Ji II - c001.cbz",
			2011, 2012, 0,
		},
		{
			"FengShenJiIII",
			"Feng Shen Ji Trilogy/Feng Shen Ji III (2012 - 2014)/Feng Shen Ji III - c001.cbz",
			2012, 2014, 0,
		},
		{
			"Toriko",
			"Toriko (2011-2018)/Toriko v07.cbz",
			2011, 2018, 0,
		},
		{
			"UnknownRun",
			"Naruto/Naruto v30.cbz",
			0, 0, 0,
		},
		{
			"SingleYear",
			"Batman (2016)/Batman 001.cbz",
			2016, 0, 0,
		},
		{
			"OngoingSeries",
			"Series (2023-present)/Series 001.cbz",
			2023, 0, 0,
		},
		{
			"OpenEndedRange",
			"Series (2012-)/Series 001.cbz",
			2012, 0, 0,
		},
		{
			"IgnoreAncestorDates",
			"Collection (1984-2025)/Unknown Series/Book.cbz",
			0, 0, 0,
		},
		{
			"RejectReversedRange",
			"Series (2025-2010)/Book.cbz",
			0, 0, 0,
		},
		{
			"AmbiguousDates",
			"Series (2010-2012) (2015-2017)/Book.cbz",
			0, 0, 0,
		},
		{
			"NoParentDirectory",
			"Standalone Book.cbz",
			0, 0, 0,
		},
		{
			"WindowsPath",
			`Comics\Batman v2 (2011-2016)\Batman 001.cbz`,
			2011, 2016, 2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := ParseFolderContext(test.path)

			assertFolderNumber(
				t, "start year", result.StartYear, test.start,
			)

			assertFolderNumber(
				t, "end year", result.EndYear, test.end,
			)

			assertFolderNumber(
				t, "run volume", result.RunVolume, test.run,
			)
		})
	}
}

// assertFolderNumber compares optional folder metadata
// while requiring unknown values to remain nil.
func assertFolderNumber(
	t *testing.T,
	field string,
	actual *int,
	expected int,
) {
	t.Helper()

	if expected == 0 {
		if actual != nil {
			t.Errorf(
				"%s: expected unknown, got %d",
				field, *actual,
			)
		}

		return
	}

	if actual == nil {
		t.Errorf(
			"%s: expected %d, got unknown",
			field, expected,
		)

		return
	}

	if *actual != expected {
		t.Errorf(
			"%s: expected %d, got %d",
			field, expected, *actual,
		)
	}
}

// TestFolderDirectory verifies that folder context retains
// the immediate parent rather than the outer collection.
func TestFolderDirectory(t *testing.T) {
	result := ParseFolderContext(
		"Collection/Publisher/Batman (2016)/Batman 001.cbz",
	)

	if result.Directory != "Batman (2016)" {
		t.Fatalf(
			"unexpected parent directory: %q",
			result.Directory,
		)
	}
}
