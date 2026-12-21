package offline

import "testing"

func TestResolveCollectionFamily(t *testing.T) {
	year := 2022
	canonicalID := int64(100)

	request := EditionRequest{
		Series: "Example Omnibus",
		Number: "01",
		Year:   &year,
	}

	original := Edition{
		ID:        100,
		Series:    "Example Omnibus",
		Publisher: "Marvel",
		Number:    "1",
		Date:      "2012-06-13",
		Format:    "collected edition",
	}

	printing := original
	printing.ID = 101
	printing.Date = "2021-00-00"
	printing.VariantOfID = &canonicalID

	candidates := []Edition{original, printing}

	t.Run("NearbyVariantPrinting", func(t *testing.T) {
		result := ResolveCollectionFamily(request, candidates)

		if result.Status != "family_candidate" ||
			result.Edition == nil ||
			result.Edition.ID != 100 {
			t.Fatalf("unexpected result: %+v", result)
		}
	})

	t.Run("NearbyCanonicalPrinting", func(t *testing.T) {
		local := request
		localYear := 2023
		local.Year = &localYear

		edition := original
		edition.Date = "2022-00-00"

		result := ResolveCollectionFamily(
			local, []Edition{edition},
		)

		if result.Status != "family_candidate" {
			t.Fatalf("unexpected result: %+v", result)
		}
	})

	t.Run("StrictResolverUnchanged", func(t *testing.T) {
		local := request
		local.Publisher = "Marvel"

		result := ResolveEdition(local, candidates)

		if result.Status != "uncertain" {
			t.Fatal("strict printing validation changed")
		}
	})

	t.Run("CompetingCanonicalFamily", func(t *testing.T) {
		other := original
		other.ID = 200

		result := ResolveCollectionFamily(
			request,
			[]Edition{original, printing, other},
		)

		if result.Status == "family_candidate" {
			t.Fatal("competing family accepted")
		}
	})

	t.Run("ConflictingPublisher", func(t *testing.T) {
		other := original
		other.ID = 200
		other.Publisher = "DC"

		result := ResolveCollectionFamily(
			request,
			[]Edition{original, printing, other},
		)

		if result.Status == "family_candidate" {
			t.Fatal("conflicting publisher accepted")
		}
	})

	t.Run("WrongVolume", func(t *testing.T) {
		local := request
		local.Number = "2"

		if ResolveCollectionFamily(local, candidates).Status ==
			"family_candidate" {
			t.Fatal("wrong volume accepted")
		}
	})

	t.Run("DistantPrinting", func(t *testing.T) {
		if ResolveCollectionFamily(
			request, []Edition{original},
		).Status == "family_candidate" {
			t.Fatal("distant printing accepted")
		}
	})

	t.Run("MissingYear", func(t *testing.T) {
		local := request
		local.Year = nil

		if ResolveCollectionFamily(local, candidates).Status ==
			"family_candidate" {
			t.Fatal("unknown year accepted")
		}
	})

	t.Run("WrongVariantFamily", func(t *testing.T) {
		wrong := printing
		otherID := int64(999)
		wrong.VariantOfID = &otherID

		if ResolveCollectionFamily(
			request, []Edition{original, wrong},
		).Status == "family_candidate" {
			t.Fatal("unrelated variant accepted")
		}
	})

	t.Run("MissingVolume", func(t *testing.T) {
		local := request
		local.Number = ""

		if ResolveCollectionFamily(local, candidates).Status ==
			"family_candidate" {
			t.Fatal("unnumbered request accepted")
		}
	})

	t.Run("CandidateLimit", func(t *testing.T) {
		oversized := make([]Edition, 200)
		copy(oversized, candidates)

		if ResolveCollectionFamily(request, oversized).Status ==
			"family_candidate" {
			t.Fatal("truncated candidates accepted")
		}
	})
}
