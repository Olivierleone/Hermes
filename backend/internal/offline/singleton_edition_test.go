package offline

import "testing"

// TestSingletonEditionResolution verifies that a local
// volume-one label can identify a unique unnumbered edition
// without accepting conflicting publication identities.
func TestSingletonEditionResolution(t *testing.T) {
	year := 2024

	request := EditionRequest{
		Series:    "Example Omnibus",
		Publisher: "Marvel Comics",
		Number:    "1",
		Year:      &year,
	}

	edition := Edition{
		ID:        100,
		Series:    "Example Omnibus",
		Publisher: "Marvel",
		Number:    "[nn]",
		Date:      "2024-05-01",
	}

	t.Run("UniqueUnnumberedEdition", func(t *testing.T) {
		result := ResolveEdition(request, []Edition{edition})

		if result.Status != "matched" ||
			result.Edition == nil ||
			result.Edition.ID != 100 {
			t.Fatalf("expected singleton match: %+v", result)
		}
	})

	t.Run("WrongYear", func(t *testing.T) {
		candidate := edition
		candidate.Date = "2023-05-01"

		if ResolveEdition(request, []Edition{candidate}).Status == "matched" {
			t.Fatal("incorrect printing year accepted")
		}
	})

	t.Run("CompetingVolume", func(t *testing.T) {
		candidate := edition
		candidate.ID = 101
		candidate.Number = "2"

		if ResolveEdition(request, []Edition{edition, candidate}).Status == "matched" {
			t.Fatal("ambiguous volume accepted")
		}
	})

	t.Run("WrongPublisher", func(t *testing.T) {
		candidate := edition
		candidate.Publisher = "DC"

		if ResolveEdition(request, []Edition{candidate}).Status == "matched" {
			t.Fatal("wrong publisher accepted")
		}
	})

	t.Run("MultiplePrintings", func(t *testing.T) {
		candidate := edition
		candidate.ID = 102
		candidate.Date = "2022-05-01"

		if ResolveEdition(request, []Edition{edition, candidate}).Status == "matched" {
			t.Fatal("multiple editions accepted by singleton fallback")
		}
	})

	t.Run("WrongVolume", func(t *testing.T) {
		local := request
		local.Number = "2"

		if ResolveEdition(local, []Edition{edition}).Status == "matched" {
			t.Fatal("volume two accepted as singleton")
		}
	})
}
