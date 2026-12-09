package database

import (
	"testing"
)

// TestUniverseClassification verifies franchise priority,
// publisher fallback, crossover hints and unknown metadata.
func TestUniverseClassification(t *testing.T) {
	cases := []struct {
		name      string
		series    string
		publisher string
		expected  []string
		evidence  string
	}{
		{
			"MarvelSuperheroes",
			"Amazing Spider-Man", "Marvel Comics",
			[]string{"marvel"}, "publisher_hint",
		},
		{
			"DC",
			"Batman", "DC Comics",
			[]string{"dc"}, "publisher_hint",
		},
		{
			"MarvelStarWars",
			"Star Wars: Darth Vader", "Marvel",
			[]string{"star-wars"}, "series_franchise_hint",
		},
		{
			"DarkHorseStarWars",
			"Star Wars: Legacy", "Dark Horse",
			[]string{"star-wars"}, "series_franchise_hint",
		},
		{
			"IDWTransformers",
			"Transformers: More Than Meets the Eye", "IDW",
			[]string{"transformers"}, "series_franchise_hint",
		},
		{
			"SkyboundTransformers",
			"Transformers", "Skybound",
			[]string{"transformers"}, "series_franchise_hint",
		},
		{
			"TMNT",
			"Teenage Mutant Ninja Turtles", "IDW",
			[]string{"tmnt"}, "series_franchise_hint",
		},
		{
			"GIJoe",
			"G.I. Joe", "IDW",
			[]string{"gi-joe"}, "series_franchise_hint",
		},
		{
			"Crossover",
			"Transformers / G.I. Joe", "IDW",
			[]string{"transformers", "gi-joe"},
			"series_franchise_hint",
		},
		{
			"AlienPredator",
			"Aliens vs. Predator", "Dark Horse",
			[]string{"alien", "predator"},
			"series_franchise_hint",
		},
		{
			"UnknownPublisher",
			"Unrecognized Series", "Image Comics",
			nil, "",
		},
		{
			"MissingSeries",
			"", "Marvel",
			nil, "",
		},
		{
			"WordBoundary",
			"The Transformership", "Unknown",
			nil, "",
		},
		{
			"AmbiguousSubstring",
			"The Invincible Iron Man", "Marvel",
			[]string{"marvel"}, "publisher_hint",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := ClassifyComicUniverse(
				UniverseClassificationInput{
					Series:    tc.series,
					Publisher: tc.publisher,
				},
			)

			if len(result) != len(tc.expected) {
				t.Fatalf("Expected %v, got %+v", tc.expected, result)
			}

			for i, expected := range tc.expected {
				if result[i].UniverseID != expected ||
					result[i].Evidence != tc.evidence {
					t.Fatalf("Unexpected suggestion: %+v", result[i])
				}
			}
		})
	}
}
