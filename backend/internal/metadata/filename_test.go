package metadata

import "testing"

// TestCleanArchiveTitle verifies that release annotations
// are removed without losing meaningful title information.
func TestCleanArchiveTitle(t *testing.T) {
	tests := []struct {
		filename string
		title    string
		year     int
	}{
		{
			"Transformers (UK) #010.cbr",
			"Transformers (UK) #010",
			0,
		},
		{
			"Transformers - Autocracy 005 (2012) (Digital) (Asgard-Empire).cbr",
			"Transformers - Autocracy 005",
			2012,
		},
		{
			"The Transformers 028 (2026) (Digital) (Shan-Empire).cbz",
			"The Transformers 028",
			2026,
		},
		{
			"Naruto (CM) v30.cbz",
			"Naruto (CM) v30",
			0,
		},
		{
			"Bleach v28 (2009) (Digital) (LostNerevarine-Empire).cbz",
			"Bleach v28",
			2009,
		},
		{
			"Feng Shen Ji III - c057 [Easy Going Scans].cbz",
			"Feng Shen Ji III - c057",
			0,
		},
		{
			"Veil - Vol.004 - We Need More Yankiis.cbz",
			"Veil - Vol.004 - We Need More Yankiis",
			0,
		},
		{
			"Batman 001 (2016) (2 Covers).cbz",
			"Batman 001",
			2016,
		},
		{
			"Transformers - Escalation 04 (of 6) (2007) (digital-Empire).cbz",
			"Transformers - Escalation 04",
			2007,
		},
		{
			"Unknown Series (Special Edition).cbz",
			"Unknown Series (Special Edition)",
			0,
		},
	}

	for _, test := range tests {
		t.Run(test.filename, func(t *testing.T) {
			title, year := cleanArchiveTitle(test.filename)

			if title != test.title {
				t.Errorf(
					"expected title %q, got %q",
					test.title, title,
				)
			}

			actualYear := 0
			if year != nil {
				actualYear = *year
			}

			if actualYear != test.year {
				t.Errorf(
					"expected year %d, got %d",
					test.year, actualYear,
				)
			}
		})
	}
}

// TestNormalizeIssueNumber verifies leading zero removal
// while retaining fractional issues and variant identifiers.
func TestNormalizeIssueNumber(t *testing.T) {
	tests := map[string]string{
		"001":      "1",
		"030":      "30",
		"000":      "0",
		"001.5":    "1.5",
		"012A":     "12A",
		"000.5":    "0.5",
		"Annual 1": "Annual 1",
		"-1":       "-1",
		"":         "",
	}

	for input, expected := range tests {
		t.Run(input, func(t *testing.T) {
			actual := normalizeIssueNumber(input)

			if actual != expected {
				t.Errorf(
					"expected %q, got %q",
					expected, actual,
				)
			}
		})
	}
}

// TestArchiveStem verifies archive names can be extracted
// from Windows and Linux-style paths.
func TestArchiveStem(t *testing.T) {
	tests := map[string]string{
		"Comics/Batman 001.cbz": "Batman 001",
		`Manga\Naruto v30.cbz`:  "Naruto v30",
		"Spider-Man 001.5.cbr":  "Spider-Man 001.5",
		"Feng Shen Ji III.cbz":  "Feng Shen Ji III",
	}

	for input, expected := range tests {
		if actual := archiveStem(input); actual != expected {
			t.Errorf(
				"expected %q, got %q",
				expected, actual,
			)
		}
	}
}

// TestParsePublicationYear verifies that publication dates
// are distinguished from series ranges and issue numbers.
func TestParsePublicationYear(t *testing.T) {
	for _, value := range []string{
		"1984", "2007", "2026",
	} {
		if parsePublicationYear(value) == nil {
			t.Errorf("valid year rejected: %s", value)
		}
	}

	for _, value := range []string{
		"001", "1984-1991", "2025-present",
		"unknown", "0", "",
	} {
		if parsePublicationYear(value) != nil {
			t.Errorf("invalid year accepted: %s", value)
		}
	}
}
