package offline

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLiveCollectionFamily(t *testing.T) {
	path := os.Getenv("HERMES_VALIDATION_CATALOG")

	if path == "" {
		t.Skip("Private catalog validation not requested")
	}

	provider, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer provider.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	fixtures := []struct {
		series string
		number string
		year   int
	}{
		{"Ultimate Spider-Man Omnibus", "1", 2022},
		{"Ultimate Spider-Man Omnibus", "2", 2023},
		{"Ultimate Spider-Man Omnibus", "3", 2023},
		{"Ultimate Spider-Man Omnibus", "4", 2024},
		{"Ultimate Spider-Man Omnibus", "5", 2025},
		{"Ultimate X-Men Omnibus", "1", 2022},
		{"Absolute Carnage Omnibus", "", 2020},
	}

	for _, fixture := range fixtures {
		t.Run(fixture.series+"_"+fixture.number, func(t *testing.T) {
			start := time.Now()

			request := EditionRequest{
				Series: fixture.series,
				Number: fixture.number,
				Year:   &fixture.year,
			}

			candidates, err := provider.FindCollectedEditions(
				ctx, request.Series, 200,
			)

			if err != nil {
				t.Fatal(err)
			}

			request.Publisher = inferEditionPublisher(
				request, candidates,
			)

			strict := ResolveEdition(request, candidates)
			selected := strict

			if strict.Status != "matched" {
				selected = ResolveCollectionFamily(
					request, candidates,
				)
			}

			t.Logf("Strict: %s (%s)",
				strict.Status, strict.Reason)

			t.Logf("Selected: %s (%s)",
				selected.Status, selected.Reason)

			t.Logf("Catalog candidates: %d", len(candidates))

			if selected.Edition == nil {
				t.Log("No edition selected")
				return
			}

			edition := selected.Edition

			t.Logf("Edition: %d | %s | %s | %s",
				edition.ID, edition.Series,
				edition.Number, edition.Date)

			links, err := provider.ListReprints(
				ctx, edition.ID,
			)

			if err != nil {
				t.Fatal(err)
			}

			coverage, err := provider.ListStoryCoverage(
				ctx, edition.ID,
			)

			if err != nil {
				t.Fatal(err)
			}

			complete := make(map[int64]bool)

			for _, story := range coverage {
				if story.Complete() {
					complete[story.IssueID] = true
				}
			}

			eligible := make(map[int64]bool)

			for _, link := range links {
				if (!link.WholeIssue &&
					!complete[link.OriginIssueID]) ||
					link.OriginalVariant ||
					link.StartYearUncertain ||
					link.StartYear == nil ||
					*link.StartYear < 1 ||
					*link.StartYear > 9999 ||
					normalizeEditionNumber(link.Number) == "" ||
					normalizeText(link.Format) == "collected edition" {
					continue
				}

				eligible[link.OriginIssueID] = true
			}

			t.Logf("Reprint records: %d", len(links))
			t.Logf("Eligible distinct issues: %d", len(eligible))
			t.Logf("Resolution time: %s", time.Since(start))
		})
	}
}
