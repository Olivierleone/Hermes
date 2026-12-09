package readinglist

import (
	"strings"
	"testing"
)

// TestCBLUnnumberedExternalIdentity preserves source
// identities without fabricating an issue number.
func TestCBLUnnumberedExternalIdentity(t *testing.T) {
	document := `
<ReadingList>
    <Name>Unnumbered fixture</Name>
    <Books>
        <Book Series="Example" Number="" Volume="1966" Year="1966">
            <Database Name="cv" Series="133048" Issue="823883"/>
        </Book>
    </Books>
</ReadingList>`

	result, err := ParseCBL(strings.NewReader(document))

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Entries) != 1 {
		t.Fatal("Unnumbered comic was discarded")
	}

	entry := result.Entries[0]

	if entry.Comic.Number != "" {
		t.Fatal("An issue number was fabricated")
	}

	if entry.Position != 1 {
		t.Fatal("Reading position was lost")
	}

	if len(entry.Databases) != 1 ||
		entry.Databases[0].IssueID != "823883" {
		t.Fatal("External identity was lost")
	}
}

// TestCBLUnnumberedUnknownYear verifies unknown publication
// years remain unknown while preserving the original value.
func TestCBLUnnumberedUnknownYear(t *testing.T) {
	document := `
<ReadingList>
    <Name>Unknown year fixture</Name>
    <Books>
        <Book Series="Example" Number="" Volume="2010" Year="0">
            <Database Name="cv" Series="33246" Issue="33246"/>
        </Book>
    </Books>
</ReadingList>`

	result, err := ParseCBL(strings.NewReader(document))

	if err != nil {
		t.Fatal(err)
	}

	entry := result.Entries[0]

	if entry.Comic.PublicationYear != nil {
		t.Fatal("Unknown publication year was fabricated")
	}

	if entry.RawYear != "0" {
		t.Fatal("Original publication year value was lost")
	}

	if entry.Comic.StartYear == nil ||
		*entry.Comic.StartYear != 2010 {
		t.Fatal("Series start year was lost")
	}
}

// TestCBLUnnumberedInvalidIdentity verifies blank issue
// numbers remain invalid without supported external IDs.
func TestCBLUnnumberedInvalidIdentity(t *testing.T) {
	tests := []struct {
		name      string
		reference string
	}{
		{
			name:      "NoReference",
			reference: "",
		},
		{
			name:      "UnknownProvider",
			reference: `<Database Name="none" Series="1" Issue="1"/>`,
		},
		{
			name:      "MissingIssue",
			reference: `<Database Name="cv" Series="1" Issue=""/>`,
		},
		{
			name:      "MissingSeries",
			reference: `<Database Name="cv" Series="" Issue="1"/>`,
		},
		{
			name:      "ZeroIdentity",
			reference: `<Database Name="cv" Series="0" Issue="0"/>`,
		},
		{
			name:      "MalformedIdentity",
			reference: `<Database Name="cv" Series="abc" Issue="xyz"/>`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			document := `<ReadingList>
                <Name>Invalid fixture</Name>
                <Books>
                    <Book Series="Example" Number="">` +
				tc.reference +
				`</Book>
                </Books>
            </ReadingList>`

			if _, err := ParseCBL(
				strings.NewReader(document),
			); err == nil {
				t.Fatal("Invalid unnumbered entry accepted")
			}
		})
	}
}

// TestCBLUnnumberedPreservesOrder verifies unnumbered
// entries do not shift adjacent reading positions.
func TestCBLUnnumberedPreservesOrder(t *testing.T) {
	document := `
<ReadingList>
    <Name>Sequence fixture</Name>
    <Books>
        <Book Series="Example" Number="1"/>
        <Book Series="Special" Number="">
            <Database Name="metron" Series="10" Issue="20"/>
        </Book>
        <Book Series="Example" Number="2"/>
    </Books>
</ReadingList>`

	result, err := ParseCBL(strings.NewReader(document))

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Entries) != 3 {
		t.Fatal("Reading positions were discarded")
	}

	expected := []string{"1", "", "2"}

	for i, entry := range result.Entries {
		if entry.Position != i+1 ||
			entry.Comic.Number != expected[i] {
			t.Fatalf("Reading sequence changed at %d", i+1)
		}
	}
}
