package characterindex

import (
	"reflect"
	"testing"

	"hermes/internal/omnibus"
)

func bridgeReference(id string, metronID int) omnibus.MetronSeriesReference {
	return omnibus.MetronSeriesReference{
		GCDID:    id,
		MetronID: metronID,
		SeriesID: 10,
		Source:   "metron",
	}
}

func TestBuildIssueIdentities(t *testing.T) {
	contents := []omnibus.IssueReference{
		{GCDID: "101"},
		{GCDID: "102"},
		{GCDID: "103", CollectionRole: "cover_only"},
		{GCDID: "104", VariantOfID: "101"},
	}

	resolved := []omnibus.MetronSeriesReference{
		bridgeReference("102", 502),
		bridgeReference("101", 501),
	}

	got, err := BuildIssueIdentities(contents, resolved)
	if err != nil {
		t.Fatal(err)
	}

	want := []IssueIdentity{
		{GCDID: "101", MetronID: 501},
		{GCDID: "102", MetronID: 502},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected identities: %+v", got)
	}
}

func TestBuildIssueIdentitiesRejectsConflicts(t *testing.T) {
	contents := []omnibus.IssueReference{
		{GCDID: "101"},
		{GCDID: "102"},
	}

	cases := []struct {
		name string
		refs []omnibus.MetronSeriesReference
	}{
		{
			"missing issue",
			[]omnibus.MetronSeriesReference{
				bridgeReference("101", 501),
			},
		},
		{
			"duplicate GCD",
			[]omnibus.MetronSeriesReference{
				bridgeReference("101", 501),
				bridgeReference("101", 502),
			},
		},
		{
			"duplicate Metron",
			[]omnibus.MetronSeriesReference{
				bridgeReference("101", 501),
				bridgeReference("102", 501),
			},
		},
		{
			"unrelated catalog issue",
			[]omnibus.MetronSeriesReference{
				bridgeReference("101", 501),
				bridgeReference("999", 502),
			},
		},
		{
			"missing GCD evidence",
			[]omnibus.MetronSeriesReference{
				bridgeReference("101", 501),
				bridgeReference("", 502),
			},
		},
		{
			"invalid provider ID",
			[]omnibus.MetronSeriesReference{
				bridgeReference("101", 501),
				bridgeReference("102", 0),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildIssueIdentities(contents, tc.refs)
			if err == nil || got != nil {
				t.Fatal("invalid bridge accepted")
			}
		})
	}
}

func TestBuildIssueIdentitiesRejectsDuplicateSource(t *testing.T) {
	contents := []omnibus.IssueReference{
		{GCDID: "101"},
		{GCDID: "0101"},
	}

	_, err := BuildIssueIdentities(
		contents,
		[]omnibus.MetronSeriesReference{
			bridgeReference("101", 501),
		},
	)

	if err == nil {
		t.Fatal("duplicate normalized identity accepted")
	}
}

func TestBuildIssueIdentitiesRejectsWrongProvider(t *testing.T) {
	ref := bridgeReference("101", 501)
	ref.Source = "unknown"

	_, err := BuildIssueIdentities(
		[]omnibus.IssueReference{{GCDID: "101"}},
		[]omnibus.MetronSeriesReference{ref},
	)

	if err == nil {
		t.Fatal("unsupported provider accepted")
	}
}
