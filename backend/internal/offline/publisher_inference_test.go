package offline

import "testing"

// TestEditionPublisherInference verifies conservative
// recovery of missing publisher metadata.
func TestEditionPublisherInference(t *testing.T) {
	year := 2024

	request := EditionRequest{
		Series: "Example Omnibus",
		Number: "2",
		Year:   &year,
	}

	edition := Edition{
		ID:        100,
		Series:    "Example Omnibus",
		Publisher: "Marvel Comics",
		Number:    "2",
		Date:      "2024-05-01",
	}

	t.Run("UniquePublisher", func(t *testing.T) {
		if got := inferEditionPublisher(
			request, []Edition{edition},
		); got != "marvel" {
			t.Fatalf("unexpected publisher: %q", got)
		}
	})

	t.Run("ConflictingPublisher", func(t *testing.T) {
		other := edition
		other.ID = 101
		other.Publisher = "DC"

		if inferEditionPublisher(
			request, []Edition{edition, other},
		) != "" {
			t.Fatal("conflicting publisher accepted")
		}
	})

	t.Run("WrongVolume", func(t *testing.T) {
		other := edition
		other.Number = "3"

		if inferEditionPublisher(
			request, []Edition{other},
		) != "" {
			t.Fatal("incorrect volume accepted")
		}
	})

	t.Run("WrongYear", func(t *testing.T) {
		other := edition
		other.Date = "2023-05-01"

		if inferEditionPublisher(
			request, []Edition{other},
		) != "" {
			t.Fatal("incorrect year accepted")
		}
	})

	t.Run("AmbiguousEdition", func(t *testing.T) {
		other := edition
		other.ID = 101

		if inferEditionPublisher(
			request, []Edition{edition, other},
		) != "" {
			t.Fatal("ambiguous edition accepted")
		}
	})

	t.Run("MissingYear", func(t *testing.T) {
		local := request
		local.Year = nil

		if inferEditionPublisher(
			local, []Edition{edition},
		) != "" {
			t.Fatal("unknown year accepted")
		}
	})

	t.Run("UnknownCatalogPublisher", func(t *testing.T) {
		other := edition
		other.Publisher = ""

		if inferEditionPublisher(
			request, []Edition{other},
		) != "" {
			t.Fatal("unknown publisher accepted")
		}
	})
}
