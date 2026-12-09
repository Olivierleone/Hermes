package offline

import "testing"

// TestNormalizeEditionTitle verifies harmless title aliases
// while preserving distinct volume identities.
func TestNormalizeEditionTitle(t *testing.T) {
	tests := []struct {
		left  string
		right string
		equal bool
	}{
		{
			"X-Men - Age of Apocalypse Omnibus",
			"X-Men: Age of Apocalypse Omnibus",
			true,
		},
		{
			"The X-Men Omnibus",
			"X-Men Omnibus",
			true,
		},
		{
			"Spider-Man Omnibus Vol. 1",
			"Spider-Man Omnibus Vol. 2",
			false,
		},
		{
			"Ultimate X-Men Omnibus",
			"Uncanny X-Men Omnibus",
			false,
		},
		{
			"Fantastic Four Omnibus",
			"Fantastic Four by John Byrne Omnibus",
			false,
		},
	}

	for _, test := range tests {
		got := normalizeEditionTitle(test.left) ==
			normalizeEditionTitle(test.right)

		if got != test.equal {
			t.Errorf(
				"title comparison %q / %q: got %v, want %v",
				test.left, test.right, got, test.equal,
			)
		}
	}
}
