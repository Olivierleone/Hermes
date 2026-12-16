package omnibus

import (
	"context"
	"testing"
)

func TestStandaloneIssueIdentityValidation(t *testing.T) {
	provider := &MetronHashProvider{}
	year := 2000
	volume := 1

	cases := []struct {
		name  string
		issue IssueReference
	}{
		{
			"missing series",
			IssueReference{
				Number:    "1",
				StartYear: &year,
				RunVolume: &volume,
			},
		},
		{
			"missing start year",
			IssueReference{
				Series:    "Ultimate Spider-Man",
				Number:    "1",
				RunVolume: &volume,
			},
		},
		{
			"missing volume",
			IssueReference{
				Series:    "Ultimate Spider-Man",
				Number:    "1",
				StartYear: &year,
			},
		},
		{
			"missing issue number",
			IssueReference{
				Series:    "Ultimate Spider-Man",
				StartYear: &year,
				RunVolume: &volume,
			},
		},
		{
			"cover only",
			IssueReference{
				Series:         "Ultimate Spider-Man",
				Number:         "1",
				StartYear:      &year,
				RunVolume:      &volume,
				CollectionRole: "cover_only",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := provider.ResolveIssueIdentity(
				context.Background(),
				tc.issue,
			)

			if err == nil {
				t.Fatal("invalid issue identity accepted")
			}
		})
	}

	t.Log("Incomplete standalone identities rejected before network access.")
}
